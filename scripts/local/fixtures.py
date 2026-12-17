import json
import os
import subprocess
import sys
import uuid
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
STATE = ROOT / '.local/fixtures.json'

def main():
    STATE.parent.mkdir(exist_ok=True)
    if STATE.exists():
        data = json.loads(STATE.read_text())
    else:
        data = {key: str(uuid.uuid4()) for key in ['owner', 'peer', 'outsider', 'template', 'revision']}
        STATE.write_text(json.dumps(data, indent=2) + '\n')
        STATE.chmod(0o600)
    for value in data.values():
        uuid.UUID(value)
    env_file = ROOT / '.env'
    values = dict(line.split('=', 1) for line in env_file.read_text().splitlines() if line and not line.startswith('#') and '=' in line)
    for key, fixture_id in [('NOTIFICATION_SENDER_IDS', data['owner']), ('NOTIFICATION_RECIPIENT_IDS', data['peer'])]:
        current = [value.strip() for value in values.get(key, '').split(',') if value.strip()]
        for value in current:
            uuid.UUID(value)
        values[key] = ','.join(dict.fromkeys(current + [fixture_id]))
    env_file.write_text('\n'.join(k + '=' + v for k, v in values.items()) + '\n')
    env_file.chmod(0o600)
    if '--seed' not in sys.argv:
        print('Local smoke identities and notification ACL prepared.')
        return
    def sql(database, query):
        subprocess.run(['docker', 'compose', '-f', 'docker-compose.local.yaml', 'exec', '-T', 'postgres', 'psql', '-v', 'ON_ERROR_STOP=1', '-U', values.get('POSTGRES_USER', 'careeria'), '-d', database], input=query, text=True, cwd=ROOT, check=True, stdout=subprocess.DEVNULL)
    ids = list(data[key] for key in ['owner', 'peer', 'outsider']) + list(json.loads(values['SERVICE_IDENTITIES']).values())
    for raw in ids:
        uuid.UUID(raw)
    rows = ','.join("('%s','active',now(),now())" % value for value in ids)
    sql('identity', 'INSERT INTO public.identities(id,status,created_at,updated_at) VALUES ' + rows + ' ON CONFLICT(id) DO NOTHING;')
    sql('identity', f"""
        INSERT INTO public.identity_emails(id, identity_id, email, is_primary, verified_at, created_at, updated_at)
        SELECT gen_random_uuid(), '{data["peer"]}', 'peer-{data["peer"]}@example.invalid', true, now(), now(), now()
        WHERE NOT EXISTS (SELECT 1 FROM public.identity_emails WHERE identity_id='{data["peer"]}')
        ON CONFLICT DO NOTHING
    """)
    sql('notification', "INSERT INTO public.notification_templates(id,template_key,status,version,created_at,updated_at) VALUES ('%s','local_smoke_%s','ACTIVE',1,now(),now()) ON CONFLICT(id) DO NOTHING; INSERT INTO public.template_revisions(id,template_id,revision,channel,locale,body_template,status,version,created_at) VALUES ('%s','%s',1,'IN_APP','en','Local smoke notification','PUBLISHED',1,now()) ON CONFLICT(id) DO NOTHING;" % (data['template'], data['template'].replace('-', ''), data['revision'], data['template']))
    print('Local smoke fixtures seeded in Identity and Notification.')

if __name__ == '__main__':
    main()
