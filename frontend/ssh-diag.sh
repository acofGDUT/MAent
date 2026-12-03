#!/bin/bash
# SSH 故障排查脚本 — 保存到服务器: /root/ssh-diag.sh
# 用法: bash /root/ssh-diag.sh

EXPECTED_FP="SHA256:ryKL3e/etAnYSQf26hI3NhU205Vx0WRDpeRjF2642o4"

GREEN="\033[32m"; YELLOW="\033[33m"; RED="\033[31m"; BLUE="\033[34m"; NC="\033[0m"
ok(){ echo -e "${GREEN}[OK]${NC}  $1"; }
warn(){ echo -e "${YELLOW}[WARN]${NC} $1"; }
bad(){ echo -e "${RED}[FAIL]${NC} $1"; }
title(){ echo; echo -e "${BLUE}===== $1 =====${NC}"; }

PROBLEMS=0

# ----- SSH 服务状态 -----
title "SSH 服务状态"

SERVICE=$(systemctl list-units --type=service --state=active 2>/dev/null | grep -oE 'ssh(d)?\.service' | head -1)
if [ -n "$SERVICE" ]; then
  ok "ssh 服务正在运行 ($SERVICE)"
else
  bad "ssh 服务未运行"
  PROBLEMS=$((PROBLEMS + 1))
fi

if sshd -t 2>/tmp/sshd-check.err; then
  ok "sshd 配置语法正确"
else
  bad "sshd 配置语法错误: $(cat /tmp/sshd-check.err)"
  PROBLEMS=$((PROBLEMS + 1))
fi

if ss -lntp | grep -qE ':22\b'; then
  ok "端口 22 正在监听"
else
  bad "端口 22 未监听"
  PROBLEMS=$((PROBLEMS + 1))
fi

ss -lntp | grep -qE ':2222\b' && ok "端口 2222 正在监听（备用端口可用）" || warn "端口 2222 未开启"

# ----- 关键配置 -----
title "SSH 关键配置"

EFFECTIVE=$(sshd -T 2>/dev/null)
PORTS=$(echo "$EFFECTIVE" | awk '$1=="port"{print $2}' | xargs)
ROOT_LOGIN=$(echo "$EFFECTIVE" | awk '$1=="permitrootlogin"{print $2}')
PUBKEY=$(echo "$EFFECTIVE" | awk '$1=="pubkeyauthentication"{print $2}')
PASSWORD=$(echo "$EFFECTIVE" | awk '$1=="passwordauthentication"{print $2}')
AUTH_KEYS=$(echo "$EFFECTIVE" | awk '$1=="authorizedkeysfile"{print $2}')
USE_DNS=$(echo "$EFFECTIVE" | awk '$1=="usedns"{print $2}')
GSSAPI=$(echo "$EFFECTIVE" | awk '$1=="gssapiauthentication"{print $2}')
MAXSTARTUPS=$(echo "$EFFECTIVE" | awk '$1=="maxstartups"{print $2}')
LOGIN_GRACE=$(echo "$EFFECTIVE" | awk '$1=="logingracetime"{print $2}')

echo "  端口:           ${PORTS:-未设置}"
echo "  Root登录:       ${ROOT_LOGIN:-未设置}"
echo "  公钥认证:       ${PUBKEY:-未设置}"
echo "  密码认证:       ${PASSWORD:-未设置}"
echo "  AuthorizedKeys: ${AUTH_KEYS:-未设置}"
echo "  UseDNS:         ${USE_DNS:-未设置}"
echo "  GSSAPI:         ${GSSAPI:-未设置}"
echo "  MaxStartups:    ${MAXSTARTUPS:-未设置}"
echo "  LoginGraceTime: ${LOGIN_GRACE:-未设置}"

[ "$PUBKEY" = "yes" ] && ok "公钥认证已启用" || { bad "公钥认证未启用"; PROBLEMS=$((PROBLEMS + 1)); }

case "$ROOT_LOGIN" in
  yes|prohibit-password|without-password) ok "Root 登录配置合理 ($ROOT_LOGIN)" ;;
  *) bad "Root 登录配置异常 ($ROOT_LOGIN)"; PROBLEMS=$((PROBLEMS + 1)) ;;
esac

[ "$PASSWORD" = "no" ] && ok "密码登录已关闭（仅密钥登录，更安全）" || warn "密码登录开启中 ($PASSWORD)"
[ "$GSSAPI" = "no" ] || warn "GSSAPI 未关闭，可能拖慢登录速度"
[ "$USE_DNS" = "no" ] || warn "UseDNS 开启，DNS 反向解析可能拖慢登录（国内网络建议关闭）"

# ----- 密钥指纹 -----
title "authorized_keys 指纹"
if [ -f /root/.ssh/authorized_keys ]; then
  KEY_COUNT=0; FOUND=0
  while IFS= read -r line; do
    case "$line" in ""|\#*) continue ;; esac
    KEY_COUNT=$((KEY_COUNT + 1))
    fp=$(printf '%s\n' "$line" | ssh-keygen -lf - 2>/dev/null)
    if echo "$fp" | grep -q "$EXPECTED_FP"; then
      FOUND=1
      ok "找到匹配密钥 (指纹: $EXPECTED_FP)"
    fi
  done < /root/.ssh/authorized_keys
  [ "$FOUND" = "1" ] || { bad "未找到 mojing.pem 对应密钥，共 $KEY_COUNT 个密钥"; PROBLEMS=$((PROBLEMS + 1)); }
  echo "  密钥总数: $KEY_COUNT"
else
  bad "/root/.ssh/authorized_keys 文件不存在"
  PROBLEMS=$((PROBLEMS + 1))
fi

# ----- SSH 日志分析 -----
title "SSH 近期日志分析 (最近 500 条)"
LOGS=$(journalctl -u ssh -u sshd -n 500 --no-pager 2>/dev/null)
ACCEPT=$(echo "$LOGS" | grep -c 'Accepted publickey' 2>/dev/null || echo 0)
FAIL=$(echo "$LOGS" | grep -cE 'Failed publickey|Failed password|Permission denied' 2>/dev/null || echo 0)
CLOSED=$(echo "$LOGS" | grep -c 'Connection closed by' 2>/dev/null || echo 0)
RESET=$(echo "$LOGS" | grep -cE 'Connection reset|kex_exchange_identification' 2>/dev/null || echo 0)

echo "  成功登录:     $ACCEPT 次"
echo "  认证失败:     $FAIL 次"
echo "  认证前断开:   $CLOSED 次"
echo "  连接重置/KEX: $RESET 次"

# ----- 服务器资源 -----
title "服务器资源"

LOAD1=$(awk '{print $1}' /proc/loadavg)
MEM_AVAIL_MB=$(( $(awk '/MemAvailable/ {print $2}' /proc/meminfo) / 1024 ))
MEM_TOTAL_MB=$(( $(awk '/MemTotal/ {print $2}' /proc/meminfo) / 1024 ))
DISK_USE=$(df -P / | awk 'NR==2 {gsub("%","",$5); print $5}')
INODE_USE=$(df -Pi / | awk 'NR==2 {gsub("%","",$5); print $5}')
CONN=$(cat /proc/sys/net/netfilter/nf_conntrack_count 2>/dev/null || echo 0)
CONNMAX=$(cat /proc/sys/net/netfilter/nf_conntrack_max 2>/dev/null || echo 0)
SYN_RECV=$(ss -ant state syn-recv 2>/dev/null | tail -n +2 | wc -l | xargs)

echo "  负载 (1min):   $LOAD1"
echo "  可用内存:      ${MEM_AVAIL_MB}MB / ${MEM_TOTAL_MB}MB"
echo "  磁盘使用:      ${DISK_USE}%"
echo "  Inode使用:     ${INODE_USE}%"
echo "  Conntrack:     ${CONN} / ${CONNMAX}"
echo "  SYN_RECV:      ${SYN_RECV}"

# 判断资源阈值
awk -v v="$LOAD1" 'BEGIN{exit !(v >= 8)}' && { warn "系统负载偏高 (${LOAD1})"; PROBLEMS=$((PROBLEMS + 1)); }
[ "$MEM_AVAIL_MB" -lt 512 ] && { bad "可用内存不足 (${MEM_AVAIL_MB}MB)"; PROBLEMS=$((PROBLEMS + 1)); }
[ "$DISK_USE" -ge 85 ] && { bad "磁盘使用率过高 (${DISK_USE}%)"; PROBLEMS=$((PROBLEMS + 1)); }
[ "$INODE_USE" -ge 85 ] && { bad "Inode 使用率过高 (${INODE_USE}%)"; PROBLEMS=$((PROBLEMS + 1)); }

if [ "$CONNMAX" != "0" ] && [ "$CONN" != "0" ]; then
  RATIO=$(( CONN * 100 / CONNMAX ))
  [ "$RATIO" -ge 80 ] && { warn "Conntrack 使用率 ${RATIO}%"; PROBLEMS=$((PROBLEMS + 1)); }
fi

[ "$SYN_RECV" -gt 100 ] && { warn "SYN_RECV 连接数偏高 (${SYN_RECV})，可能遭受 SYN Flood"; PROBLEMS=$((PROBLEMS + 1)); }

# ----- 最终结论 -----
title "结论"

if [ "$PROBLEMS" -eq 0 ]; then
  ok "服务器 SSH 服务、配置、密钥、资源均正常"
  echo
  echo "如果仍无法连接，排查方向："
  echo "  1. 本地网络 / 代理"
  echo "  2. 云安全组 / 防火墙规则"
  echo "  3. 云防护产品（如 DDoS 高防、WAF）"
  echo "  4. EIP / NAT 网关配置"
else
  bad "发现 ${PROBLEMS} 项异常，请根据上述 [FAIL] 标记逐一修复"
fi
