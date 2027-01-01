from PIL import Image,ImageDraw
P=[(22,76),(22,28),(50,56),(78,28),(78,66)];T=[(63,63),(93,63),(78,86)];k=10.24
S=lambda l:[(x*k,y*k) for x,y in l]
bg=Image.new('RGBA',(1024,1024));ImageDraw.Draw(bg).rounded_rectangle((0,0,1023,1023),230,fill='#120e2b')
m=Image.new('L',(1024,1024));d=ImageDraw.Draw(m);d.line(S(P),fill=255,width=123,joint='curve');d.polygon(S(T),fill=255)
for x,y,r in((22,76,9),(78,66,6)):d.ellipse((x*k-r*k,y*k-r*k,x*k+r*k,y*k+r*k),fill=255)
gr=Image.new('RGBA',(1024,1024));g=ImageDraw.Draw(gr)
for x in range(1024):
    t=min(max((x-130)/764,0),1);g.line((x,0,x,1023),fill=tuple(int(a+(b-a)*t) for a,b in zip((61,227,255),(255,79,163)))+(255,))
bg.paste(gr,(0,0),m);bg.save('icon.ico',sizes=[(s,s) for s in(16,24,32,48,64,128,256)]);bg.resize((512,512)).save('logo.png')
open('logo.svg','w').write('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><linearGradient id="g" gradientUnits="userSpaceOnUse" x1="13" x2="87"><stop stop-color="#3de3ff"/><stop offset="1" stop-color="#ff4fa3"/></linearGradient><rect width="100" height="100" rx="22" fill="#120e2b"/><path d="M22 76V28L50 56L78 28V66" fill="none" stroke="url(#g)" stroke-width="12" stroke-linejoin="round" stroke-linecap="round"/><circle cx="22" cy="76" r="9" fill="url(#g)"/><path d="M63 63H93L78 86Z" fill="url(#g)"/></svg>')
