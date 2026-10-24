@echo off

:: cx.bat - cmd.exe wrapper for the cx directory jumper.
::
:: Usage: cx.bat <alias>
::   e.g.  cx.bat github
::
:: Pass the alias explicitly: the interactive picker needs a real console on
:: stdin, and this wrapper's for /f pipes cx.exe's stdin, so bare "cx.bat"
:: cannot show the picker. cx.exe detects that and fails with a hint.
:: Use the PowerShell function for the interactive picker.
::
:: NOTE: no "setlocal" here. With setlocal the for /f body does not execute
:: the captured cd line under some environments (verified live over SSH on
:: Windows Server 2025); without it the jump works.

for /f "delims=" %%a in ('cx.exe %*') do (
    %%a
)
