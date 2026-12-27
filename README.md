<div dir="rtl">

<img src="logo.png" width="96" alt="M L.Share">

# M L.Share (Medo Local Share)

نقل ملفات بين الكمبيوتر والموبايل على نفس الشبكة المحلية، من غير إنترنت ومن غير حسابات.
Local network file sharing for Windows, with a browser interface for phones.

## المميزات
- إرسال واستقبال بين الكمبيوتر والموبايلات، وكل ملف محتاج موافقة المستلم.
- الموبايل مش محتاج تطبيق: امسح الـ QR وافتح المتصفح.
- الرفع للكمبيوتر على أجزاء، مع مراجعة كل جزء بـ SHA-256 واستكمال لو اتقطع.
- اختيار فولدر الحفظ، واسمك اللي بيظهر للناس.
- زر لمنع البرنامج من الإنترنت عن طريق Windows Firewall.
- تنبيه لما ينزل إصدار جديد.

## التثبيت
1. نزّل `Setup` من صفحة [Releases](https://github.com/mohammadsalem-7/ML-Share/releases).
2. ثبّته وسيب اختيار الـ Firewall متعلّم.
3. خلّي الشبكة في ويندوز **Private**.

## الاستخدام
- **من الموبايل:** امسح الـ QR، اكتب اسمك، اختار المستلم، وابعت.
- **من الكمبيوتر:** افتح الصفحة على الموبايل، وبعدها دوس "ابعت ملفات" جنب اسمه.
- **لكمبيوتر تاني:** لازم يكون مشغّل البرنامج.

## حدود لازم تعرفها
- الاتصال HTTP **من غير تشفير**، فاستخدمه على شبكة تثق فيها بس.
- نقل الفولدرات مش مدعوم لسه.
- الاستكمال والمراجعة بـ SHA-256 للرفع على الكمبيوتر المستقبل بس.
- شبكات الضيوف أو AP isolation ممكن تمنع الأجهزة توصل لبعض.

## البناء من السورس
محتاج Go (1.22 أو أحدث، ويفضّل إصدار لسه مدعوم) و NSIS:

<div dir="ltr">

```
go build -ldflags -H=windowsgui -o MLShare.exe
makensis setup.nsi
```

</div>

## الحقوق
© 2026 Mohammad Salem (MEDO). All rights reserved. التفاصيل في [LICENSE](LICENSE.txt)، وتراخيص المكتبات في [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES.txt).

[Portfolio](https://mohammadsalem-7.github.io/me/)

</div>
