@echo off
rem ============================================================
rem  AUTO 2.0 - Execucao pelo Agendador de Tarefas
rem  - Entra na propria pasta (nao depende de "Iniciar em")
rem  - Grava log em auto2_log.txt
rem  - Nao usa pause (nao trava em execucao oculta)
rem  - Repassa o codigo de saida para o Agendador
rem ============================================================
setlocal
cd /d "%~dp0"
chcp 1252 >nul
set "LOG=%~dp0auto2_log.txt"

call :rotate
echo ============================================>> "%LOG%"
echo [%date% %time%] Iniciando AUTO 2.0 (agendador) em "%~dp0">> "%LOG%"

if not exist "config.env" (
    echo [%date% %time%] ERRO: config.env nao encontrado em "%~dp0">> "%LOG%"
    exit /b 1
)

if not exist "auto2.exe" (
    echo [%date% %time%] ERRO: auto2.exe nao encontrado em "%~dp0">> "%LOG%"
    exit /b 1
)

auto2.exe >> "%LOG%" 2>&1
set "RC=%ERRORLEVEL%"

(echo [%date% %time%] Finalizado com codigo %RC%)>> "%LOG%"
exit /b %RC%

:rotate
if not exist "%LOG%" goto :eof
for %%A in ("%LOG%") do if %%~zA GTR 1048576 move /y "%LOG%" "%LOG%.old" >nul
goto :eof
