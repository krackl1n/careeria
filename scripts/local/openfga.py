import json
import os
import time
import uuid
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
BASE_URL = 'http://127.0.0.1:18081'

def request(path, data=None):
    body = None if data is None else json.dumps(data).encode()
    req = urllib.request.Request(BASE_URL + path, data=body, headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(req, timeout=5) as response:
        return json.load(response)

def main():
    global BASE_URL
    env_file = ROOT / '.env'
    values = dict(line.split('=', 1) for line in env_file.read_text().splitlines() if line and not line.startswith('#') and '=' in line)
    BASE_URL = os.getenv('OPENFGA_BOOTSTRAP_URL') or 'http://127.0.0.1:' + values.get('OPENFGA_HTTP_PUBLISHED_PORT', '18081')
    model = json.loads((ROOT / 'deploy/openfga/local-model.json').read_text())
    registration = os.getenv("ALLOW_COMPANY_REGISTRATION") == "true"
    if registration:
        platform = next(t for t in model["type_definitions"] if t["type"] == "platform")
        types = platform["metadata"]["relations"]["create_company"]["directly_related_user_types"]
        types.append({"type": "user", "wildcard": {}})
        # Contextual roles come from Company and apply only to the resource being checked.
        vacancy = next(t for t in model["type_definitions"] if t["type"] == "vacancy")
        roles = ("owner", "recruiter")
        for role in roles:
            vacancy["relations"][role] = {"this": {}}
            vacancy["metadata"]["relations"][role] = {"directly_related_user_types": [{"type": "user"}]}
        for resource, permissions in [
            (next(t for t in model["type_definitions"] if t["type"] == "company"), ("can_create_vacancy", "can_view_vacancies")),
            (vacancy, ("can_view", "can_edit", "can_publish", "can_archive", "can_restore", "can_close")),
        ]:
            for permission in permissions:
                children = [resource["relations"][permission]]
                children.extend({"computedUserset": {"relation": role}} for role in roles)
                resource["relations"][permission] = {"union": {"child": children}}
        by_type = {t["type"]: t for t in model["type_definitions"]}
        for kind, role, permissions in [
            ("candidate", "authenticated", ["apply"]),
            ("vacancy", "authenticated", ["apply"]),
            ("application", "applicant", ["view_application", "withdraw_application", "view_offer", "respond_offer"]),
            ("application", "vacancy_author", ["view_application", "manage_application", "manage_interview", "manage_offer", "view_offer"]),
        ]:
            resource = by_type[kind]
            resource["relations"][role] = {"this": {}}
            resource["metadata"]["relations"][role] = {"directly_related_user_types": [{"type": "user"}]}
            for permission in permissions:
                current = resource["relations"][permission]
                children = current.get("union", {}).get("child", [current])
                children.append({"computedUserset": {"relation": role}})
                resource["relations"][permission] = {"union": {"child": children}}
    for attempt in range(30):
        try:
            request('/healthz')
            break
        except (OSError, ValueError):
            if attempt == 29:
                raise
            time.sleep(1)
    stores = request('/stores?page_size=100').get('stores', [])
    store = next((item for item in stores if item['name'] == 'careeria-local'), None)
    if store is None:
        store = request('/stores', {'name': 'careeria-local'})
    store_id = store['id']
    previous = values.get('OPENFGA_AUTHORIZATION_MODEL_ID')
    current = None
    if previous and values.get('OPENFGA_STORE_ID') == store_id:
        try:
            current = request('/stores/' + store_id + '/authorization-models/' + previous).get('authorization_model')
        except urllib.error.HTTPError:
            pass
    if current and current.get('type_definitions') == model['type_definitions']:
        model_id = previous
    else:
        model_id = request('/stores/' + store_id + '/authorization-models', model)['authorization_model_id']
    actor = values.get("COMPANY_INVITATION_EXPIRY_ACTOR")
    grants = []
    if registration:
        grants.append(("user:*", "create_company"))
    if actor:
        grants.append(("user:" + str(uuid.UUID(actor)), "expire_invitations"))
    for user, relation in grants:
        key = {"user": user, "relation": relation, "object": "platform:careeria"}
        base = "/stores/" + store_id
        if not request(base + "/read", {"tuple_key": key, "consistency": "HIGHER_CONSISTENCY"}).get("tuples"):
            request(base + "/write", {"writes": {"tuple_keys": [key]}, "authorization_model_id": model_id})
    values['OPENFGA_STORE_ID'] = store_id
    values['OPENFGA_AUTHORIZATION_MODEL_ID'] = model_id
    temp = env_file.with_suffix('.env.tmp')
    fd = os.open(temp, os.O_CREAT | os.O_WRONLY | os.O_TRUNC, 0o600)
    with os.fdopen(fd, 'w') as stream:
        stream.write('\n'.join(k + '=' + v for k, v in values.items()) + '\n')
    temp.replace(env_file)
    print('Local OpenFGA store and model are ready; service permissions configured.')

if __name__ == '__main__':
    main()
