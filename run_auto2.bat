@echo off
rem ============================================================
rem  AUTO 2.0 - Execucao interativa (duplo clique ou cmd)
rem  - Entra na propria pasta
rem  - Grava log em auto2_log.txt
rem  - Detalhes do programa em auto2_execucao.log
rem ============================================================
setlocal
cd /d "%~dp0"
chcp 1252 >nul
title AUTO 2.0 - Exportacao Balanca Toledo
set "LOG=%~dp0auto2_log.txt"

call :rotate
echo ============================================>> "%LOG%"
echo [%date% %time%] Iniciando AUTO 2.0 (interativo) em "%~dp0">> "%LOG%"

echo ============================================
echo  AUTO 2.0 - Exportacao Balanca Toledo
echo  Replica logica validada do CISS (PHP/INFOMAKER)
echo ============================================
echo.

if not exist "config.env" goto :erro_config
if not exist "auto2.exe" goto :erro_exe

auto2.exe
set "RC=%ERRORLEVEL%"
(echo [%date% %time%] Finalizado com codigo %RC%)>> "%LOG%"

echo.
if not "%RC%"=="0" (
    echo FALHOU com codigo %RC%.
    echo Ultimas linhas de auto2_execucao.log:
    if exist "auto2_execucao.log" powershell -NoProfile -Command "Get-Content 'auto2_execucao.log' -Tail 8"
) else (
    echo Concluido com sucesso.
)
echo.
echo Verifique: C:\toledo\ITENSMGV.txt
echo Logs: auto2_log.txt e auto2_execucao.log
echo.
pause
exit /b %RC%

:erro_config
echo ERRO: config.env nao encontrado em "%~dp0"
echo [%date% %time%] ERRO: config.env nao encontrado>> "%LOG%"
echo.
pause
exit /b 1

:erro_exe
echo ERRO: auto2.exe nao encontrado em "%~dp0"
echo [%date% %time%] ERRO: auto2.exe nao encontrado>> "%LOG%"
echo.
pause
exit /b 1

:rotate
if not exist "%LOG%" goto :eof
for %%A in ("%LOG%") do if %%~zA GTR 1048576 move /y "%LOG%" "%LOG%.old" >nul
goto :eof
