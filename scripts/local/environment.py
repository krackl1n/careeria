import datetime
import json
import os
import secrets
import uuid
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

def read(path):
    if not path.exists():
        return {}
    return dict(line.split('=', 1) for line in path.read_text().splitlines() if line and not line.startswith('#') and '=' in line)

def main():
    path = ROOT / '.env'
    values = read(path)
    legacy = bool(values) and 'POSTGRES_HOST' not in values and any(key.startswith('VACANCY_POSTGRES_') for key in values)
    if legacy:
        backup = Path.home() / '.local/state/careeria'
        backup.mkdir(parents=True, exist_ok=True)
        saved = backup / ('env-before-local-start-' + datetime.datetime.now().strftime('%Y%m%d-%H%M%S'))
        fd = os.open(saved, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
        with os.fdopen(fd, 'wb') as stream:
            stream.write(path.read_bytes())
        print('Legacy environment backed up to ' + str(saved))
        values = {}
    fresh = not values
    defaults = read(ROOT / '.env.example')
    for key, value in defaults.items():
        values.setdefault(key, value)
    for key in ['POSTGRES_PASSWORD', 'S3_SECRET_KEY', 'IDENTITY_DIRECTORY_SERVICE_TOKEN', 'IDENTITY_RECIPIENT_SERVICE_TOKEN', 'LIVEKIT_API_SECRET']:
        if not values.get(key):
            values[key] = secrets.token_hex(32)
    local_targets = {'OPENFGA_GRPC_TARGET': 'openfga:8081', 'FILE_GRPC_TARGET': 'file:50056', 'HIRING_GRPC_TARGET': 'hiring:50053', 'IDENTITY_GRPC_TARGET': 'identity:50052'}
    for key, target in local_targets.items():
        if fresh or values.get(key) in ('', defaults.get(key)):
            values[key] = target
    if not values.get('KAFKA_BROKERS'):
        values['KAFKA_BROKERS'] = 'kafka:9092'
    if not values.get("COMPANY_INVITATION_EXPIRY_ACTOR"):
        values["COMPANY_INVITATION_EXPIRY_ACTOR"] = str(uuid.uuid4())
    identities = json.loads(values.get('SERVICE_IDENTITIES') or '{}')
    for service in ['candidate', 'communication', 'assessment']:
        identities.setdefault(service, str(uuid.uuid4()))
    values['SERVICE_IDENTITIES'] = json.dumps(identities, separators=(',', ':'))
    if path.exists():
        path.chmod(0o600)
    fd = os.open(path, os.O_CREAT | os.O_TRUNC | os.O_WRONLY, 0o600)
    with os.fdopen(fd, 'w') as stream:
        stream.write('\n'.join(k + '=' + v for k, v in values.items()) + '\n')
    print('Local environment is ready; credentials remain in .env.')

if __name__ == '__main__':
    main()
