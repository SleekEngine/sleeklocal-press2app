; SleekLocal Press2App - Zero-Admin Per-User Windows Installer (Inno Setup 6)
; Built by SleekEngine (https://sleeklocal.com/press2app)
; License: MIT
;
; Compile via:
;   ISCC.exe /DMyAppVersion=0.1.0 /DBinDir="<bin-dir>" /DOutDir="<out-dir>" /DRepoRoot="<repo-root>" packaging\sleeklocal-press2app.iss

#ifndef MyAppVersion
  #define MyAppVersion "0.1.0"
#endif

#ifndef BinDir
  #define BinDir "..\.local\release\v0.1.0\bin"
#endif

#ifndef OutDir
  #define OutDir "..\.local\release\v0.1.0"
#endif

#ifndef RepoRoot
  #define RepoRoot ".."
#endif

[Setup]
AppId={{8D6B2A15-7C39-4E8B-9F2A-31C4A7E2109B}
AppName=SleekLocal Press2App
AppVersion={#MyAppVersion}
AppVerName=SleekLocal Press2App {#MyAppVersion}
AppPublisher=SleekEngine
AppPublisherURL=https://sleeklocal.com/press2app
AppSupportURL=https://github.com/SleekEngine/sleeklocal-press2app/issues
AppUpdatesURL=https://github.com/SleekEngine/sleeklocal-press2app/releases
DefaultDirName={localappdata}\Programs\SleekLocal\Press2App
DefaultGroupName=SleekLocal Press2App
DisableProgramGroupPage=yes
; Strictly per-user, zero-Admin / zero-UAC installer.
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
ChangesEnvironment=yes
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
SetupIconFile={#RepoRoot}\internal\tray\assets\press2app.ico
UninstallDisplayIcon={app}\slpress2app-desktop.exe
UninstallDisplayName=SleekLocal Press2App
OutputDir={#OutDir}
OutputBaseFilename=SleekLocal-Press2App-v{#MyAppVersion}-windows-amd64-setup
LicenseFile={#RepoRoot}\LICENSE
CloseApplications=force
CloseApplicationsFilter=slpress2app-desktop.exe,slpress2appd.exe,slpress2app.exe
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "addpath"; Description: "Add slpress2app CLI to your Windows PATH (no admin required)"; GroupDescription: "CLI & Environment:"
Name: "desktopicon"; Description: "Create a Desktop shortcut"; GroupDescription: "Shortcuts:"; Flags: unchecked

[Files]
Source: "{#BinDir}\slpress2app.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#BinDir}\slpress2appd.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#BinDir}\slpress2app-desktop.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#RepoRoot}\internal\tray\assets\press2app.ico"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#RepoRoot}\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#RepoRoot}\README.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\SleekLocal Press2App\SleekLocal Press2App"; Filename: "{app}\slpress2app-desktop.exe"; IconFilename: "{app}\press2app.ico"; Comment: "Launch SleekLocal Press2App Studio"
Name: "{autoprograms}\SleekLocal Press2App\Uninstall SleekLocal Press2App"; Filename: "{uninstallexe}"
Name: "{autodesktop}\SleekLocal Press2App"; Filename: "{app}\slpress2app-desktop.exe"; IconFilename: "{app}\press2app.ico"; Tasks: desktopicon; Comment: "Launch SleekLocal Press2App Studio"

[Run]
Filename: "{app}\slpress2app-desktop.exe"; Description: "Launch SleekLocal Press2App"; Flags: nowait postinstall skipifsilent

[Code]
var
  DataDirPage: TInputDirWizardPage;
  HasExistingHome: Boolean;
  ExistingHomeDir: string;

const
  DRIVE_FIXED = 3;

function GetDriveTypeW(lpRootPathName: string): Cardinal;
  external 'GetDriveTypeW@kernel32.dll stdcall';

function GetVolumeInformationW(
  lpRootPathName: string;
  lpVolumeNameBuffer: string;
  nVolumeNameSize: DWORD;
  var lpVolumeSerialNumber: DWORD;
  var lpMaximumComponentLength: DWORD;
  var lpFileSystemFlags: DWORD;
  lpFileSystemNameBuffer: string;
  nFileSystemNameSize: DWORD
): Boolean;
  external 'GetVolumeInformationW@kernel32.dll stdcall';

function IsNTFSFixedDrive(const RootPath: string): Boolean;
var
  VolName, FSName: string;
  Serial, MaxCompLen, Flags: DWORD;
  FreeBytes, TotalBytes: Int64;
begin
  Result := False;
  if GetDriveTypeW(RootPath) <> DRIVE_FIXED then
    Exit;
  VolName := StringOfChar(#0, 256);
  FSName := StringOfChar(#0, 256);
  if not GetVolumeInformationW(RootPath, VolName, 255, Serial, MaxCompLen, Flags, FSName, 255) then
    Exit;
  if Pos(#0, FSName) > 0 then
    FSName := Copy(FSName, 1, Pos(#0, FSName) - 1);
  if Uppercase(Trim(FSName)) <> 'NTFS' then
    Exit;
  if not GetSpaceOnDisk64(RootPath, FreeBytes, TotalBytes) then
    Exit;
  // Require at least 512 MB free so tiny recovery partitions are skipped.
  Result := FreeBytes >= 536870912;
end;

function PickDefaultDataDir: string;
begin
  // Default to D:\SleekLocal-Press2App-Data when D: exists as a writable NTFS drive.
  if IsNTFSFixedDrive('D:\') then
  begin
    Result := 'D:\SleekLocal-Press2App-Data';
    Exit;
  end;
  Result := ExpandConstant('{localappdata}\SleekLocal\Press2App\data');
end;

function UnescapeTomlString(const S: string): string;
var
  I: Integer;
begin
  Result := '';
  I := 1;
  while I <= Length(S) do
  begin
    if (S[I] = '\') and (I < Length(S)) then
    begin
      case S[I + 1] of
        '\': Result := Result + '\';
        '"': Result := Result + '"';
      else
        Result := Result + S[I] + S[I + 1];
      end;
      I := I + 2;
    end
    else
    begin
      Result := Result + S[I];
      I := I + 1;
    end;
  end;
end;

function ReadExistingHomePointer: string;
var
  PointerFile, Line, KeyPart, ValPart: string;
  Lines: TArrayOfString;
  I, EqPos, Q1, Q2: Integer;
begin
  Result := '';
  PointerFile := ExpandConstant('{localappdata}\SleekLocal\Press2App\home.toml');
  if not FileExists(PointerFile) then
    Exit;
  if not LoadStringsFromFile(PointerFile, Lines) then
    Exit;
  for I := 0 to GetArrayLength(Lines) - 1 do
  begin
    Line := Trim(Lines[I]);
    if (Line = '') or (Line[1] = '#') then
      Continue;
    EqPos := Pos('=', Line);
    if EqPos <= 0 then
      Continue;
    KeyPart := Lowercase(Trim(Copy(Line, 1, EqPos - 1)));
    if KeyPart <> 'home' then
      Continue;
    ValPart := Trim(Copy(Line, EqPos + 1, Length(Line) - EqPos));
    if (Length(ValPart) >= 2) and (ValPart[1] = '"') then
    begin
      Q1 := 1;
      Q2 := Length(ValPart);
      while (Q2 > Q1) and (ValPart[Q2] <> '"') do
        Q2 := Q2 - 1;
      if Q2 > Q1 then
      begin
        Result := Trim(UnescapeTomlString(Copy(ValPart, Q1 + 1, Q2 - Q1 - 1)));
        if Result <> '' then
          Exit;
      end;
    end;
  end;
end;

procedure StopRunningPress2App(const AppDir: string);
var
  CliExe: string;
  ResultCode: Integer;
begin
  CliExe := AppDir + '\slpress2app.exe';
  if FileExists(CliExe) then
  begin
    // Graceful daemon stop first with brief wait so SQLite WAL / builds flush cleanly before force-kill.
    Exec(CliExe, 'daemon stop', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
    Sleep(1500);
  end;
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/IM slpress2app-desktop.exe', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Sleep(400);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM slpress2app-desktop.exe', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM slpress2appd.exe', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
end;

procedure InitializeWizard;
var
  DefaultDataDir: string;
begin
  ExistingHomeDir := ReadExistingHomePointer;
  HasExistingHome := (ExistingHomeDir <> '');
  if HasExistingHome then
    DefaultDataDir := ExistingHomeDir
  else
    DefaultDataDir := PickDefaultDataDir;

  DataDirPage := CreateInputDirPage(
    wpSelectDir,
    'Choose Apps & Data Folder',
    'Where should SleekLocal Press2App store your mobile app projects, exports, caches, and WebView2 data?',
    'Select a folder on any drive (defaults to D:\SleekLocal-Press2App-Data when D: is available) to keep your C: drive clean. ' +
    'Only a tiny home.toml pointer file is stored under %LOCALAPPDATA%\SleekLocal\Press2App.',
    False,
    'SleekLocal-Press2App-Data'
  );
  DataDirPage.Add('Apps & Data Folder:');
  DataDirPage.Values[0] := DefaultDataDir;
end;

function IsUnsafeDataDir(const RawDir: string; var Reason: string): Boolean;
var
  CleanDir, NormDir, UserProfile, WinDir, ProgFiles, ProgFiles86: string;
  FindRec: TFindRec;
  HasAnyEntry: Boolean;
begin
  Result := False;
  Reason := '';
  CleanDir := RemoveBackslashUnlessRoot(Trim(RawDir));
  if CleanDir = '' then
  begin
    Result := True;
    Reason := 'Please choose a dedicated Apps & Data folder (for example D:\SleekLocal-Press2App-Data).';
    Exit;
  end;
  if Pos(';', CleanDir) > 0 then
  begin
    Result := True;
    Reason := 'The Apps & Data folder path cannot contain a semicolon (;).';
    Exit;
  end;
  if (Length(CleanDir) <= 3) and (Length(CleanDir) >= 2) and (CleanDir[2] = ':') then
  begin
    Result := True;
    Reason := 'Cannot use a drive root (' + CleanDir + '). Please choose a dedicated subfolder such as ' + CleanDir[1] + ':\SleekLocal-Press2App-Data.';
    Exit;
  end;

  NormDir := Lowercase(CleanDir);
  WinDir := Lowercase(RemoveBackslashUnlessRoot(ExpandConstant('{win}')));
  ProgFiles := Lowercase(RemoveBackslashUnlessRoot(ExpandConstant('{autopf}')));
  ProgFiles86 := Lowercase(RemoveBackslashUnlessRoot(GetEnv('ProgramFiles(x86)')));
  UserProfile := Lowercase(RemoveBackslashUnlessRoot(GetEnv('USERPROFILE')));

  if (WinDir <> '') and ((NormDir = WinDir) or (Pos(WinDir + '\', NormDir) = 1)) then
  begin
    Result := True;
    Reason := 'Cannot place Press2App data inside the Windows system folder.';
    Exit;
  end;
  if (ProgFiles <> '') and ((NormDir = ProgFiles) or (Pos(ProgFiles + '\', NormDir) = 1)) then
  begin
    Result := True;
    Reason := 'Cannot place Press2App data inside Program Files.';
    Exit;
  end;
  if (ProgFiles86 <> '') and ((NormDir = ProgFiles86) or (Pos(ProgFiles86 + '\', NormDir) = 1)) then
  begin
    Result := True;
    Reason := 'Cannot place Press2App data inside Program Files (x86).';
    Exit;
  end;
  if (UserProfile <> '') and (
      (NormDir = UserProfile) or
      (NormDir = UserProfile + '\desktop') or
      (NormDir = UserProfile + '\documents') or
      (NormDir = UserProfile + '\downloads')) then
  begin
    Result := True;
    Reason := 'Cannot use your user profile, Desktop, Documents, or Downloads directly. Please choose a dedicated subfolder such as ' + CleanDir + '\SleekLocal-Press2App-Data.';
    Exit;
  end;

  // If the folder already exists and contains files, require config.toml so unrelated user folders are never adopted.
  if DirExists(CleanDir) and (not FileExists(CleanDir + '\config.toml')) then
  begin
    HasAnyEntry := False;
    if FindFirst(CleanDir + '\*', FindRec) then
    begin
      try
        repeat
          if (FindRec.Name <> '.') and (FindRec.Name <> '..') then
          begin
            HasAnyEntry := True;
            Break;
          end;
        until not FindNext(FindRec);
      finally
        FindClose(FindRec);
      end;
    end;
    if HasAnyEntry then
    begin
      Result := True;
      Reason := 'The selected folder already contains other files and is not an existing Press2App data folder. Please pick a new or empty subfolder.';
      Exit;
    end;
  end;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  Reason: string;
begin
  Result := True;
  if (DataDirPage <> nil) and (CurPageID = DataDirPage.ID) and (not HasExistingHome) then
  begin
    if IsUnsafeDataDir(DataDirPage.Values[0], Reason) then
    begin
      MsgBox(Reason, mbError, MB_OK);
      Result := False;
    end;
  end;
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := False;
  // On upgrades with a valid existing home.toml pointer, preserve the user's Apps & Data folder automatically.
  if HasExistingHome and (PageID = DataDirPage.ID) then
    Result := True;
end;

function GetDataDir(Param: string): string;
begin
  if HasExistingHome and (ExistingHomeDir <> '') then
  begin
    Result := ExistingHomeDir;
    Exit;
  end;
  Result := Trim(DataDirPage.Values[0]);
  if Result = '' then
    Result := PickDefaultDataDir;
end;

procedure AddDirToUserPath(const Dir: string);
var
  OldPath, Remaining, Entry, CleanDir, TargetUpper, NewPath: string;
  P: Integer;
begin
  if not RegQueryStringValue(HKCU, 'Environment', 'Path', OldPath) then
    OldPath := '';
  CleanDir := RemoveBackslashUnlessRoot(Trim(Dir));
  if CleanDir = '' then
    Exit;
  TargetUpper := Uppercase(CleanDir);
  Remaining := OldPath;
  while Length(Remaining) > 0 do
  begin
    P := Pos(';', Remaining);
    if P > 0 then
    begin
      Entry := Trim(Copy(Remaining, 1, P - 1));
      Delete(Remaining, 1, P);
    end
    else
    begin
      Entry := Trim(Remaining);
      Remaining := '';
    end;
    if (Entry <> '') and (Uppercase(RemoveBackslashUnlessRoot(Entry)) = TargetUpper) then
      Exit;
  end;
  if (Length(OldPath) > 0) and (OldPath[Length(OldPath)] <> ';') then
    NewPath := OldPath + ';' + CleanDir
  else
    NewPath := OldPath + CleanDir;
  RegWriteExpandStringValue(HKCU, 'Environment', 'Path', NewPath);
end;

procedure RemoveDirFromUserPath(const Dir: string);
var
  OldPath, Entry, ResultPath, TargetUpper: string;
  P: Integer;
begin
  if not RegQueryStringValue(HKCU, 'Environment', 'Path', OldPath) then
    Exit;
  TargetUpper := Uppercase(RemoveBackslashUnlessRoot(Dir));
  ResultPath := '';
  while Length(OldPath) > 0 do
  begin
    P := Pos(';', OldPath);
    if P > 0 then
    begin
      Entry := Trim(Copy(OldPath, 1, P - 1));
      Delete(OldPath, 1, P);
    end
    else
    begin
      Entry := Trim(OldPath);
      OldPath := '';
    end;
    if (Entry <> '') and (Uppercase(RemoveBackslashUnlessRoot(Entry)) <> TargetUpper) then
    begin
      if ResultPath <> '' then
        ResultPath := ResultPath + ';';
      ResultPath := ResultPath + Entry;
    end;
  end;
  RegWriteExpandStringValue(HKCU, 'Environment', 'Path', ResultPath);
end;

function PrepareToInstall(var NeedsRestart: Boolean): string;
begin
  Result := '';
  StopRunningPress2App(ExpandConstant('{app}'));
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  DataDir, CliExe: string;
  ResultCode: Integer;
begin
  if CurStep = ssPostInstall then
  begin
    DataDir := GetDataDir('');
    ForceDirectories(DataDir);
    CliExe := ExpandConstant('{app}\slpress2app.exe');
    // On fresh installs (no existing home.toml), initialize the chosen Apps & Data folder via slpress2app init --home.
    if (not HasExistingHome) and FileExists(CliExe) then
    begin
      if (not Exec(CliExe, 'init --home "' + DataDir + '"', '', SW_HIDE, ewWaitUntilTerminated, ResultCode)) or (ResultCode <> 0) then
      begin
        if not WizardSilent then
          MsgBox('SleekLocal Press2App could not initialize its Apps & Data folder at:' + #13#10 + DataDir + #13#10#13#10 + 'Please ensure the drive is writable or run "slpress2app init --home <path>" manually.', mbError, MB_OK);
      end;
    end;
    if WizardIsTaskSelected('addpath') then
      AddDirToUserPath(ExpandConstant('{app}'));
  end;
end;

procedure DeletePress2AppOwnedData(const DataDir: string);
var
  OwnedDirs: array[0..13] of string;
  OwnedFiles: array[0..4] of string;
  I: Integer;
  Target: string;
begin
  if (Trim(DataDir) = '') or (not DirExists(DataDir)) then
    Exit;

  OwnedDirs[0] := 'apps';
  OwnedDirs[1] := 'cache';
  OwnedDirs[2] := 'exports';
  OwnedDirs[3] := 'logs';
  OwnedDirs[4] := 'preview-cache';
  OwnedDirs[5] := 'runtimes';
  OwnedDirs[6] := 'services';
  OwnedDirs[7] := 'tmp';
  OwnedDirs[8] := 'snapshots';
  OwnedDirs[9] := 'updates';
  OwnedDirs[10] := 'webview2';
  OwnedDirs[11] := 'metro-cache';
  OwnedDirs[12] := 'templates';
  OwnedDirs[13] := 'ab';

  for I := 0 to GetArrayLength(OwnedDirs) - 1 do
  begin
    Target := AddBackslash(DataDir) + OwnedDirs[I];
    if DirExists(Target) then
      DelTree(Target, True, True, True);
  end;

  OwnedFiles[0] := 'config.toml';
  OwnedFiles[1] := 'secrets.dpapi';
  OwnedFiles[2] := 'state.db';
  OwnedFiles[3] := 'state.db-wal';
  OwnedFiles[4] := 'state.db-shm';

  for I := 0 to GetArrayLength(OwnedFiles) - 1 do
  begin
    Target := AddBackslash(DataDir) + OwnedFiles[I];
    if FileExists(Target) then
      DeleteFile(Target);
  end;

  // Remove the root data folder ONLY if it is now empty (never deletes unrelated user files).
  RemoveDir(DataDir);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  DataDir, PointerDir: string;
begin
  if CurUninstallStep = usUninstall then
  begin
    StopRunningPress2App(ExpandConstant('{app}'));
    RemoveDirFromUserPath(ExpandConstant('{app}'));
    // Offer optional cleanup of Press2App-owned data + home.toml pointer (defaults to Keep / No).
    DataDir := ReadExistingHomePointer;
    if (DataDir <> '') and (not UninstallSilent) then
    begin
      if MsgBox('Also remove your SleekLocal Press2App apps, exports, caches, and home.toml pointer?' + #13#10#13#10 + 'Folder: ' + DataDir + #13#10#13#10 + 'Choose No to keep your projects for a future reinstall.', mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
      begin
        DeletePress2AppOwnedData(DataDir);
        PointerDir := ExpandConstant('{localappdata}\SleekLocal\Press2App');
        if DirExists(PointerDir) then
          DelTree(PointerDir, True, True, True);
      end;
    end;
  end;
end;
