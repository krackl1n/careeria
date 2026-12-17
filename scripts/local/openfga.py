import json
import os
import time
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
    BASE_URL = 'http://127.0.0.1:' + values.get('OPENFGA_HTTP_PUBLISHED_PORT', '18081')
    model = json.loads((ROOT / 'deploy/openfga/local-model.json').read_text())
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
    values['OPENFGA_STORE_ID'] = store_id
    values['OPENFGA_AUTHORIZATION_MODEL_ID'] = model_id
    temp = env_file.with_suffix('.env.tmp')
    fd = os.open(temp, os.O_CREAT | os.O_WRONLY | os.O_TRUNC, 0o600)
    with os.fdopen(fd, 'w') as stream:
        stream.write('\n'.join(k + '=' + v for k, v in values.items()) + '\n')
    temp.replace(env_file)
    print('Local OpenFGA store and model are ready; no user permissions granted.')

if __name__ == '__main__':
    main()
