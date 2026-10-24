@echo off

:: cx.cmd - cmd.exe wrapper for the cx directory jumper.
:: The real binary is cx.bin next to this file; "cx" resolves here
:: (PATHEXT) so both "cx" (interactive) and "cx <alias>" go through the
:: for /f capture which executes the printed cd line.
:: NOTE: no "setlocal" - verified it breaks for /f cd execution.

for /f "delims=" %%a in ('"%~dp0cx.bin" %*') do (
    %%a
)
