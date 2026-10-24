@echo off
setlocal enabledelayedexpansion

:: cx.bat - cmd.exe wrapper for the cx directory jumper.
::
:: Run cx.exe and execute each "cd ..." line it prints. The alias is passed
:: through as %1, so the picker (which needs a real console on stdin) never
:: runs inside the for /f pipe:
::
::   cx.bat work
::
:: Bare "cx.bat" fails with a hint instead of hanging: cx.exe detects the
:: non-terminal stdin and errors out. Use the PowerShell function for the
:: interactive picker.

for /f "delims=" %%a in ('cx.exe %*') do (
    %%a
)
endlocal
