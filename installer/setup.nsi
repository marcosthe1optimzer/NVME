!if /FileExists "${NSISDIR}/Stubs/lzma_solid-amd64-unicode"
 Target amd64-unicode
!endif
Unicode true
!include "WordFunc.nsh"
!include "MUI2.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
!include "LogicLib.nsh"
!include "Sections.nsh"
!include "FileFunc.nsh"
Name "NVME 1.5.4"
!define REL "..\release\1.5.4"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\NVME"
OutFile "${REL}\NVME-Setup.exe"
InstallDir "$PROGRAMFILES64\NVME"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
VIProductVersion "1.5.4.0"
VIAddVersionKey "ProductName" "NVME"
VIAddVersionKey "ProductVersion" "1.5.4"
VIAddVersionKey "FileVersion" "1.5.4"
VIAddVersionKey "FileDescription" "NVME Windows x64 Setup"
VIAddVersionKey "CompanyName" "NVME Project"
VIAddVersionKey "LegalCopyright" "NVME Project"
!define MUI_ICON "NVME.ico"
!define MUI_UNICON "NVME.ico"
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE ValidateTarget
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_NOTCHECKED
!define MUI_FINISHPAGE_RUN_FUNCTION Launch
!define MUI_FINISHPAGE_TEXT "NVME is installed. Start it from the Start menu as your normal user. Setup made no performance changes. Review Recovery, Optimize, Extreme and Game QoS before uninstalling."
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
Function Launch
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\NVME.exe"'
FunctionEnd
Var Previous
Function ValidateTarget
 ${GetRoot} "$INSTDIR" $2
 StrCmp $2 "" bad
 StrCmp $INSTDIR "$2" bad
 StrCmp $INSTDIR "$2\" bad
 StrCmp $Previous "" fresh
 StrCmp $Previous "$INSTDIR" space
 MessageBox MB_ICONSTOP "To move NVME, uninstall the current copy first. Your history stays in your user profile."
 Abort
 fresh:
 IfFileExists "$INSTDIR\*.*" 0 space
 FindFirst $0 $1 "$INSTDIR\*.*"
 loop:
 StrCmp $1 "" end
 StrCmp $1 "." next
 StrCmp $1 ".." next
 FindClose $0
 bad:
 MessageBox MB_ICONSTOP "Choose a dedicated empty NVME folder on a local drive."
 Abort
 next:
 FindNext $0 $1
 Goto loop
 end:
 FindClose $0
 space:
 System::Call 'kernel32::GetDriveTypeW(w "$2\") i.r4'
 IntCmp $4 3 valid bad bad
 valid:
 ${DriveSpace} "$2\" "/D=F /S=M" $3
 IntCmp $3 35 enough low enough
 low:
 MessageBox MB_ICONSTOP "NVME Setup requires 35 MiB free on the selected drive."
 Abort
 enough:
FunctionEnd
Function .onInit
 SetRegView 64
 SetShellVarContext all
 ${IfNot} ${RunningX64}
 MessageBox MB_ICONSTOP "NVME requires x64 Windows."
 Abort
 ${EndIf}
 ReadRegStr $0 HKLM "Software\Microsoft\Windows NT\CurrentVersion" "CurrentBuildNumber"
 IntCmp $0 19045 ok bad ok
 bad:
 MessageBox MB_ICONSTOP "Windows 10 22H2 or Windows 11 required."
 Abort
 ok:
 ReadRegStr $0 HKLM "${KEY}" "DisplayVersion"
 StrCmp $0 "" done
 StrCmp $0 "1.5.4" repair
 ${VersionCompare} "$0" "1.5.4" $1
 StrCmp $1 "1" 0 repair
 MessageBox MB_ICONSTOP "A newer version is already installed."
 Abort
 repair:
 ReadRegStr $Previous HKLM "${KEY}" "InstallLocation"
 StrCmp $Previous "" 0 +2
 StrCpy $Previous "$PROGRAMFILES64\NVME"
 StrCpy $INSTDIR "$Previous"
 MessageBox MB_OKCANCEL "Repair or upgrade NVME? Close NVME first. History and profiles will be kept." IDOK done
 Abort
 done:
FunctionEnd
Section "NVME for Windows x64" Required
 SectionIn RO
 Call ValidateTarget
 ClearErrors
 SetOutPath "$INSTDIR"
 IfErrors fail
 SetOverwrite try
 ClearErrors
 File /oname=NVME.next "${REL}\NVME.exe"
 File /oname=CLI.next "${REL}\NVME-CLI.exe"
 IfErrors fail
 Delete "$INSTDIR\NVME.previous"
 Delete "$INSTDIR\CLI.previous"
 ClearErrors
 IfFileExists "$INSTDIR\NVME.exe" 0 +2
 Rename "$INSTDIR\NVME.exe" "$INSTDIR\NVME.previous"
 IfErrors fail
 IfFileExists "$INSTDIR\NVME-CLI.exe" 0 +2
 Rename "$INSTDIR\NVME-CLI.exe" "$INSTDIR\CLI.previous"
 IfErrors rollback
 Rename "$INSTDIR\NVME.next" "$INSTDIR\NVME.exe"
 IfErrors rollback
 Rename "$INSTDIR\CLI.next" "$INSTDIR\NVME-CLI.exe"
 IfErrors rollbackApp
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 IfErrors rollbackBoth
 File /oname=README.md "..\docs\USER-GUIDE.md"
 File /oname=LICENSE.txt "..\LICENSE"
 File /oname=Go-LICENSE.txt "..\docs\notices\Go-LICENSE.txt"
 File /oname=x-sys-LICENSE.txt "..\docs\notices\x-sys-LICENSE.txt"
 File /oname=NSIS.txt "..\docs\notices\NSIS.txt"
 WriteRegStr HKLM "${KEY}" "InstallLocation" "$INSTDIR"
 WriteRegStr HKLM "${KEY}" "DisplayName" "NVME"
 WriteRegStr HKLM "${KEY}" "Publisher" "NVME Project"
 WriteRegStr HKLM "${KEY}" "DisplayVersion" "1.5.4"
 WriteRegStr HKLM "${KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
 WriteRegStr HKLM "${KEY}" "DisplayIcon" "$INSTDIR\NVME.exe"
 CreateShortcut "$SMPROGRAMS\NVME.lnk" "$INSTDIR\NVME.exe"
 Delete "$INSTDIR\NVME.previous"
 Delete "$INSTDIR\CLI.previous"
 Goto done
 rollbackBoth:
 Delete "$INSTDIR\NVME-CLI.exe"
 rollbackApp:
 Delete "$INSTDIR\NVME.exe"
 rollback:
 Rename "$INSTDIR\NVME.previous" "$INSTDIR\NVME.exe"
 Rename "$INSTDIR\CLI.previous" "$INSTDIR\NVME-CLI.exe"
 fail:
 Delete "$INSTDIR\NVME.next"
 Delete "$INSTDIR\CLI.next"
 MessageBox MB_ICONSTOP "Close all NVME windows, check free space and retry."
 Abort
 done:
SectionEnd
Section /o "Desktop shortcut"
 CreateShortcut "$DESKTOP\NVME.lnk" "$INSTDIR\NVME.exe"
SectionEnd
Section "Uninstall"
 SetRegView 64
 SetShellVarContext all
 ReadRegStr $0 HKLM "${KEY}" "InstallLocation"
 StrCmp $0 "$INSTDIR" +3
 MessageBox MB_ICONSTOP "Use the uninstaller from the registered NVME installation."
 Abort
 MessageBox MB_YESNOCANCEL|MB_ICONQUESTION "Open NVME first? Choose Yes to review Recovery, Optimize, Extreme and Game QoS. No removes the app and leaves settings, Defender protections, plans and recovery records in place. Temporary game rules expire on restart." IDYES recover IDNO remove
 Abort
 recover:
 Exec '"$WINDIR\explorer.exe" "$INSTDIR\NVME.exe"'
 Abort
 remove:
 ClearErrors
 Delete "$INSTDIR\NVME.exe"
 Delete "$INSTDIR\NVME-CLI.exe"
 IfErrors 0 +3
 MessageBox MB_ICONSTOP "Close NVME and retry uninstall."
 Abort
 Delete "$DESKTOP\NVME.lnk"
 Delete "$SMPROGRAMS\NVME.lnk"
 Delete "$INSTDIR\README.md"
 Delete "$INSTDIR\LICENSE.txt"
 Delete "$INSTDIR\Go-LICENSE.txt"
 Delete "$INSTDIR\x-sys-LICENSE.txt"
 Delete "$INSTDIR\NSIS.txt"
 DeleteRegKey HKLM "${KEY}"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
SectionEnd
