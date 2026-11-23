
@echo off
REM ============================================================
REM CRIACAO DA TASK AGENDADA - BALANCA MGV6 (TOLEDO)
REM Executar como Administrador
REM ============================================================

schtasks /Create ^
 /TN "Gerar Balanca MGV6 Toledo 1x por Hora" ^
 /TR "C:\xampp\htdocs\Auto\gerar_balanca_mgv6.bat" ^
 /SC HOURLY ^
 /ST 00:07 ^
 /RL HIGHEST ^
 /F

echo.
if %ERRORLEVEL% EQU 0 (
    echo Tarefa criada com sucesso!
) else (
    echo Erro ao criar a tarefa.
)

pause
exit /b %ERRORLEVEL%
