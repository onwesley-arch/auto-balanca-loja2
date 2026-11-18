@echo off
REM ============================================================
REM CRIACAO DA TASK AGENDADA - BALANCIA MGV6 (TOLEDO)
REM Uso: executar como Administrador na maquina de destino
REM ============================================================
schtasks /Create /TN "Gerar Balanca MGV6 Toledo 1x por Hora" /TR "C:\xampp\htdocs/Auto/gerar_balanca_mgv6.bat" /SC HOURLY /ST 00:07 /F
exit /b %ERRORLEVEL%
