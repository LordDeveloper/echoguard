#!/usr/bin/env bash
set -euo pipefail
[[ $EUID -eq 0 ]] || { echo "Run as root";exit 1; }
if [[ -f /etc/systemd/system/echoguard.service ]];then
 systemctl stop echoguard.service
 systemctl disable echoguard.service
 rm -f /etc/systemd/system/echoguard.service
 systemctl daemon-reload
fi
rm -f /usr/local/sbin/echoguard /usr/local/sbin/echoguard.previous
rm -f /usr/local/libexec/echoguard/tuctl /usr/local/libexec/echoguard/tuctl.new
# Preserve config and shared Tutu installation. Running daemon removes owned objects on shutdown.
echo "EchoGuard removed. /etc/echoguard and shared tuctl retained intentionally."
