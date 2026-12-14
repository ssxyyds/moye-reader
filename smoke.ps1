$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
using System.Diagnostics;
using System.Text;
public class ReaderTestWindow {
    delegate bool Visit(IntPtr hwnd,IntPtr data);
    [DllImport("user32.dll")] static extern bool EnumThreadWindows(uint id, Visit cb, IntPtr data);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr hwnd,StringBuilder text,int max);
    public static IntPtr Find(Process app){
        IntPtr found=IntPtr.Zero;
        foreach(ProcessThread thread in app.Threads){
            EnumThreadWindows((uint)thread.Id,(hwnd,data)=>{
                var text=new StringBuilder(512);GetWindowText(hwnd,text,512);
                if(text.ToString().Contains("墨页"))found=hwnd;
                return true;
            },IntPtr.Zero);
        }
        return found;
    }
}
"@
$doc = Join-Path $PSScriptRoot 'build\bin\阅读测试.md'
if(Test-Path -LiteralPath $doc){throw '测试文件已存在，停止测试'}
Set-Content -LiteralPath $doc -Value "# 初始章节`n`n用于测试外部修改。"
$app=Start-Process -FilePath (Join-Path $PSScriptRoot 'build\bin\MoYe.exe') -WindowStyle Hidden -Environment @{WEBVIEW2_USER_DATA_FOLDER=(Join-Path $PSScriptRoot 'build\bin\test-profile')} -ArgumentList ('"'+$doc+'"') -PassThru
try {
  function Test-Heading($target) {
    for($i=0;$i -lt 22;$i++){
      Start-Sleep -Milliseconds 350
      $app.Refresh()
      if($app.HasExited){throw '未正常启动'}
      $hwnd=[ReaderTestWindow]::Find($app);if($hwnd -eq 0){continue}
      $win=[Windows.Automation.AutomationElement]::FromHandle($hwnd)

      if($win.Current.Name.Contains($target)){Write-Output "读取成功：$target";return}
    }
    throw "未检测到 $target，窗口标题：$($win.Current.Name)"
  }
  Test-Heading '初始章节'
  Set-Content -LiteralPath $doc -Value "# 修改后的章节`n`n普通保存后无需重新打开。"
  Test-Heading '修改后的章节'
} finally {
  if(!$app.HasExited){$null=$app.CloseMainWindow();if(!$app.WaitForExit(3000)){$app.Kill()}}
  Remove-Item -LiteralPath $doc
}



