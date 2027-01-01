# Medo
import subprocess,json,time,hashlib,os,shutil,urllib.request as u
B='http://127.0.0.1:47811';os.path.exists('/tmp/sent.json') and os.remove('/tmp/sent.json');shutil.rmtree('/tmp/r',1);os.path.exists('/tmp/r.json') and os.remove('/tmp/r.json')
def start():
    [os.path.exists(f) and os.remove(f) for f in ('/tmp/folder.txt',)]
    p=subprocess.Popen(['/tmp/ml','-port','47811','-dir','/tmp/r','-key','k','-db','/tmp/r.json','-open=false'],stdout=-3,stderr=-3);time.sleep(.5);return p
def req(path,data=None,h={},m=None):
    try:
        r=u.urlopen(u.Request(B+path,data,h,method=m));return r.status,r.read()
    except u.HTTPError as e:return e.code,b''
def check(n,c):print('PASS' if c else 'FAIL',n)
p=start();d=os.urandom(6_000_000);A={'X-Admin':'k'}
off=lambda n:req('/api/offer',json.dumps({'Sender':'t','Files':[{'path':n,'size':len(d)}]}).encode())
check('traversal rejected',off('../x')[0]==400)
t=json.loads(off('a/f.bin')[1]);H={'X-Token':t['Token']}
def put(o,c,bad=False):return req(f"/api/chunk?id={t['ID']}&file=0&offset={o}",c,{**H,'X-SHA256':'0' if bad else hashlib.sha256(c).hexdigest()},'PUT')[0]
a,b=d[:4<<20],d[4<<20:]
check('blocked before approval',put(0,a)==403)
check('admin needs key',req('/api/admin')[0]==403)
check('bad Host blocked',req('/',h={'Host':'evil.com:47811'})[0]==403)
check('bad Origin blocked',req('/',h={'Origin':'http://evil.com'})[0]==403)
req('/api/admin',f"id={t['ID']}&action=accept".encode(),{**A,'Content-Type':'application/x-www-form-urlencoded'})
check('corrupt chunk rejected',put(0,a,True)==422)
check('first chunk',put(0,a)==200)
check('replay rejected',put(0,a)==409)
p.kill();p.wait();p=start()
check('resume after restart',put(len(a),b)==200)
check('hash matches',open(f"/tmp/r/a/f.bin",'rb').read()==d)
p.kill()
p=start();t=json.loads(off('a/f.bin')[1]);H={'X-Token':t['Token']}
req('/api/admin',f"id={t['ID']}&action=accept".encode(),{**A,'Content-Type':'application/x-www-form-urlencoded'});put(0,a);put(len(a),b)
check('keeps both on same name',os.path.exists('/tmp/r/a/f (1).bin'))
check('logo and font served',req('/logo.svg')[0]==200 and req('/fonts/cairo-arabic-400.woff2')[0]==200)
p.kill()
p=start();import socket
D={'X-Device':'a'*32};check('device registers',req('/api/me?name=phone',h=D)[0]==200)
S=json.loads(req('/api/admin',h=A)[1]);pid=S['peers'][0]['ID']
check('send needs key',req(f'/api/send?to={pid}&name=x.txt',b'hi')[0]==403)
req(f'/api/send?to={pid}&name=x.txt',b'hi',A);o=json.loads(req('/api/me?name=phone',h=D)[1])['offers'][0]
check('device downloads',req('/api/get?id='+o['ID'])==(200,b'hi'))
socket.socket(socket.AF_INET,socket.SOCK_DGRAM).sendto(('MLSHARE1|'+'b'*32+'|47811|PC2').encode(),('127.0.0.1',47800));time.sleep(.3)
check('discovery',json.loads(req('/api/admin',h=A)[1])['found'][0]['Name']=='PC2');p.kill()
p=start()
x=json.loads(req('/api/admin',h=A)[1]);check('sent state done',any(o['State']=='done' for o in x['out']))
check('folder needs key',req('/api/folder?path=/tmp/n2',b'')[0]==403)
req('/api/folder?path=/tmp/n2',b'',A);check('folder changed',json.loads(req('/api/admin',h=A)[1])['dir']=='/tmp/n2');p.kill();os.remove('/tmp/folder.txt')
