"""Provision isolated demo users via the local registration flow, including Mailpit."""
import concurrent.futures
import http.cookiejar
import json
import os
from pathlib import Path
import secrets
import subprocess
import urllib.request
import urllib.error

ROOT = Path('.local/workspace/demo')
URL = 'http://127.0.0.1:13000/api/bff/'
NAMES = ['Ольга Морозова', 'Никита Сазонов', 'Алёна Ларина', 'Антон Соколов',
         'Кира Яковлева', 'Алексей Белов', 'Дарья Власова', 'Илья Миронов',
         'Вера Лукина', 'Роман Орлов', 'Наталья Зайцева', 'Денис Крылов',
         'Софья Лебедева', 'Семён Попов', 'Мария Полякова', 'Артём Романов',
         'Виктория Королёва', 'Лев Максимов', 'Анна Волкова', 'Павел Козлов',
         'Зоя Белова', 'Юрий Кузнецов', 'Елена Макарова', 'Максим Петров']

def account(i):
    path = ROOT / f'account-{i:02}.json'
    if not path.exists():
        path.write_text(json.dumps(dict(email=f'demo-{i}-{secrets.token_hex(5)}@example.invalid',
                                        password=secrets.token_hex(18)+'aB1!')))
    record = json.loads(path.read_text())
    jar = http.cookiejar.CookieJar()
    browser = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar), urllib.request.ProxyHandler({}))
    def api(route, data=None, method=None):
        headers = {'Content-Type':'application/json'}
        for c in jar:
            if c.name=='careeria_csrf':
                headers['x-csrf-token']=c.value
        req=urllib.request.Request(URL+route, json.dumps(data).encode() if data else None,headers,method=method)
        with browser.open(req,timeout=25) as response:
            return json.load(response)
    api('session')
    first,last=NAMES[i].split()
    if 'id' in record:
        result=api('auth/login',dict(identifier=record['email'],password=record['password'],portalSide='CANDIDATE'))
    else:
        try:
            result=api('auth/register',dict(termsRevision='2026-12-18',role='CANDIDATE',givenName=first,familyName=last,**record))
        except urllib.error.HTTPError as error:
            if error.code!=409:
                raise
            result=api('auth/login',dict(identifier=record['email'],password=record['password'],portalSide='CANDIDATE'))
    for _ in range(4):
        if not result.get('step'):
            break
        if result['step']=='emailVerification':
            code=subprocess.check_output(['make','-s','mail'],env={**os.environ,'EMAIL':record['email']},text=True).strip()
            result=api('auth/continue',dict(code=code))
        else:
            assert result['step'] in ('consent','mfaEnrollment')
            result=api('auth/continue',dict(confirm=True))
    user=result['user']
    if 'id' in record and record['id']!=user['id']:
        raise RuntimeError('Demo identity changed')
    record.update(id=user['id'],candidate=user['candidateId'],name=NAMES[i])
    path.write_text(json.dumps(record,ensure_ascii=False,indent=2)+'\n')
    api('session',method='DELETE')
    return {k:record[k] for k in ('id','candidate','name')}

if __name__=='__main__':
    os.umask(0o077)
    ROOT.mkdir(parents=True,exist_ok=True)
    with concurrent.futures.ThreadPoolExecutor(3) as pool:
        users=list(pool.map(account,range(len(NAMES))))
    (ROOT/'users.json').write_text(json.dumps(users,ensure_ascii=False))
    print(len(users),'local identities verified')
