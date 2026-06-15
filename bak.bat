# 备份系统环境变量
reg export "HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "$env:USERPROFILE\system_env_backup.reg" /y
# 备份用户环境变量
reg export "HKCU\Environment" "$env:USERPROFILE\user_env_backup.reg" /y