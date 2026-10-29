@echo off

:: cx.cmd - cmd.exe wrapper for the cx directory jumper.
:: The real binary is cx.core.exe next to this file; "cx" resolves here
:: (PATHEXT) so both "cx" (interactive) and "cx <alias>" go through the
:: for /f capture which executes the printed cd line.
:: The captured line is re-run as `cd /d <path>`: cmd's cd without /d only
:: sets the target drive's remembered directory and never switches drives
:: (C:\> cd d:\xx stays on C:). /d is harmless for same-drive jumps.
:: NOTE: no "setlocal" - verified it breaks for /f cd execution.

for /f "delims=" %%a in ('"%~dp0cx.core.exe" %*') do (
    for /f "tokens=1,*" %%b in ("%%a") do (
        cd /d %%c
    )
)
