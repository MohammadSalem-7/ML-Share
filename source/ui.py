# Medo
import subprocess,time,os,shutil
from playwright.sync_api import sync_playwright
shutil.rmtree('/tmp/u',1);os.makedirs('/tmp/u/d');open('/tmp/u/a.txt','w').write('medo')
p=subprocess.Popen(['/tmp/ml','-port','47813','-dir','/tmp/u/d','-db','/tmp/u/h.json','-key','k','-open=false'],stdout=-3,stderr=-3);time.sleep(.5)
B='http://127.0.0.1:47813/'
with sync_playwright() as w:
    br=w.chromium.launch();E=[];h=br.new_page(viewport={'width':1100,'height':900});m=br.new_page(accept_downloads=True)
    for g in (h,m):g.on('pageerror',lambda x:E.append(str(x)));g.set_default_timeout(8000)
    m.goto(B);m.fill('input[placeholder]','TestPhone');h.goto(B+'#k')
    h.wait_for_selector('text=TestPhone')
    with h.expect_file_chooser() as f:h.click('text=ابعت ملفات')
    f.value.set_files('/tmp/u/a.txt')
    with m.expect_download() as d:m.click('text=قبول وتنزيل')
    print('PC->phone',open(d.value.path()).read()=='medo');m.wait_for_selector('b:has-text("تم التحميل")');h.wait_for_selector('b:has-text("تم الإرسال")')
    m.set_input_files('input[type=file]','/tmp/u/a.txt');m.click('button:text-is("إرسال")');h.click('button:text-is("قبول")');m.wait_for_selector('p:has-text("الملفات وصلت")');print('phone->PC True')
    m2=br.new_page(accept_downloads=True);m2.on('pageerror',lambda x:E.append(str(x)));m2.goto(B);m2.evaluate("localStorage.setItem('name','Phone2')");m2.reload()
    m.wait_for_selector('option:has-text("Phone2")',state='attached');m.select_option('#to',label=m.locator('option:has-text("Phone2")').last.inner_text());m.set_input_files('input[type=file]','/tmp/u/a.txt');m.click('button:text-is("إرسال")')
    with m2.expect_download() as d:m2.click('text=قبول وتنزيل')
    print('phone->phone',open(d.value.path()).read()=='medo')
    h.once('dialog',lambda x:x.accept('MedoPC'));h.click('text=غيّر اسمك');m.wait_for_selector('option:has-text("MedoPC")',state='attached');print('name True')
    h.once('dialog',lambda x:x.accept());h.click('text=امسح السجل');h.wait_for_selector('h2:has-text("طلبات الاستلام")');print('clear True')
    h.click('text=وقّف السيرفر');h.wait_for_selector('nav >> text=السيرفر واقف');h.click('text=شغّل السيرفر');h.wait_for_selector('nav >> text=السيرفر شغال');print('server chip True')
    h.click('text=اقفل النت عن البرنامج');h.wait_for_selector('.toast:has-text("ماتغيرش")');print('block message shown')
    time.sleep(8);h.screenshot(path='/tmp/shot.png',full_page=True);print('errors',E)
p.kill()
