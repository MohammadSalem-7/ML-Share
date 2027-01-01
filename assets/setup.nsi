; Medo
Unicode true
!include MUI2.nsh
!define MUI_ICON icon.ico
!define MUI_UNICON icon.ico
Name "M L.Share"
OutFile "M L.Share Setup.exe"
InstallDir "$PROGRAMFILES64\M L.Share"
RequestExecutionLevel admin
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Arabic"
Section "M L.Share"
 SectionIn RO
 SetOutPath $INSTDIR
 nsExec::ExecToLog 'taskkill /IM MLShare.exe /F'
 File MLShare.exe
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$SMPROGRAMS\M L.Share.lnk" "$INSTDIR\MLShare.exe"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MLShare" "DisplayName" "M L.Share"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MLShare" "DisplayVersion" "0.7"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MLShare" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd
Section "السماح بالاتصال من الشبكة الخاصة (Firewall)"
 nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="M L.Share"'
 nsExec::ExecToLog 'netsh advfirewall firewall add rule name="M L.Share" dir=in action=allow program="$INSTDIR\MLShare.exe" protocol=TCP localport=47800 profile=private remoteip=localsubnet'
 Pop $0
 nsExec::ExecToLog 'netsh advfirewall firewall add rule name="M L.Share" dir=in action=allow program="$INSTDIR\MLShare.exe" protocol=UDP localport=47800 profile=private remoteip=localsubnet'
 Pop $1
 StrCmp $0 0 +2
 MessageBox MB_OK "تعذر إضافة قاعدة Firewall."
SectionEnd
Section /o "اختصار على سطح المكتب"
 CreateShortcut "$DESKTOP\M L.Share.lnk" "$INSTDIR\MLShare.exe"
SectionEnd
Section "Uninstall"
 nsExec::ExecToLog 'netsh advfirewall firewall delete rule name=MLShare-Block'
 nsExec::ExecToLog 'taskkill /IM MLShare.exe /F'
 nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="M L.Share"'
 Delete "$INSTDIR\MLShare.exe"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 Delete "$SMPROGRAMS\M L.Share.lnk"
 Delete "$DESKTOP\M L.Share.lnk"
 DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MLShare"
SectionEnd

Function .onInit
 ReadRegStr $R0 HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MLShare" "UninstallString"
 StrCmp $R0 "" done
 ReadRegStr $R2 HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MLShare" "DisplayVersion"
 MessageBox MB_YESNO|MB_ICONQUESTION "فيه نسخة قديمة ($R2) متثبتة. تحب أمسحها وأكمل التثبيت؟ ملفاتك المستلمة مش هتتمسح." IDYES remove
 Abort
 remove:
 StrCpy $R1 $R0 -15 1
 StrCpy $INSTDIR $R1
 ExecWait '"$R1\Uninstall.exe" /S _?=$R1'
 Delete "$R1\Uninstall.exe"
 done:
FunctionEnd
