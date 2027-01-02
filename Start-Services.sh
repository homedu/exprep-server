#!/usr/bin/env bash

set -uo pipefail

##########################################################

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
pushd ${SCRIPT_DIR} > /dev/null
on_exit() {
    popd > /dev/null
}

##########################################################

SESSION_NAME="exprep-services"

NATS_PORT=4222 # NATS 默认客户端端口，根据 conf 文件修改
NATS_WS_PORT=9222 # NATS WS 端口，根据 conf 文件修改

# 窗口名 -> 启动命令 (使用普通数组，保证顺序，兼容性更好)
WINDOW_NAMES=(
    "nats-server"
    "exprep-server"
)

CONFIG_PATH="./config/nats-server.conf"

WINDOW_CMDS=(
    "nats-server -c ${CONFIG_PATH}"
    "./exprep-server"
)

##########################################################

echo "正在检查 tmux 会话..."

# 1. 检查是否已经存在同名的 tmux 会话
tmux has-session -t "${SESSION_NAME}" 2>/dev/null

[[ $? -eq 0 ]] && {
    echo "❌ 警告: tmux 会话 '${SESSION_NAME}' 已经存在。"
    echo "请先使用 'tmux kill-session -t ${SESSION_NAME}' 关闭旧会话，或更改脚本中的 SESSION_NAME。"
    exit 1
}

echo "正在创建 tmux 会话 '${SESSION_NAME}' 并依次创建各个 window..."

# 2. 创建 session，同时创建第一个 window (nats-server)
tmux new-session -d -s "${SESSION_NAME}" -n "${WINDOW_NAMES[0]}" "${WINDOW_CMDS[0]}"

# 3. 给 nats-server 一点启动初始化的时间，再启动依赖它的服务
sleep 3

# 4. 依次创建剩余的 window
for i in "${!WINDOW_NAMES[@]}"; do
    if [[ "$i" -eq 0 ]]; then
        continue # 第一个 window 已经在上面创建
    fi
    tmux new-window -t "${SESSION_NAME}" -n "${WINDOW_NAMES[$i]}" "${WINDOW_CMDS[$i]}"
done

echo "--------------------------------------------------"
echo "已创建所有 window, 等待 3 秒后逐一检查各服务启动状态..."
echo "--------------------------------------------------"

sleep 3

# ---------------------------------------------------------------------------
# 检查 nats-server
# ---------------------------------------------------------------------------

PID=$(pgrep -f "nats-server")
PID=$(printf '%s' "${PID}" | tr '\n' ' ' | tr -s ' ')

if [[ -n "${PID}" ]]; then
    echo "✅ [nats-server] 进程检查: nats-server 正在运行! (PID: ${PID})"

    if command -v ss &> /dev/null; then
        PORT_CHECK=$(ss -tlnp | grep "${NATS_PORT}")
        PORT_CHECK_WS=$(ss -tlnp | grep "${NATS_WS_PORT}")
    elif command -v netstat &> /dev/null; then
        PORT_CHECK=$(netstat -tlnp | grep "${NATS_PORT}")
        PORT_CHECK_WS=$(netstat -tlnp | grep "${NATS_WS_PORT}")
    fi

    if [[ -n "${PORT_CHECK}" && -n "${PORT_CHECK_WS}" ]]; then
        echo "✅ [nats-server] 端口检查: 端口 ${NATS_PORT} 和 ${NATS_WS_PORT} 正在被监听，服务运行正常。"
    else
        echo "⚠️  [nats-server] 提示: 进程虽然存在，但未探测到端口 ${NATS_PORT} 或 ${NATS_WS_PORT} 的监听状态。"
        echo "     可能是配置文件中更改了默认端口，或服务正在启动中。"
    fi
else
    echo "❌ [nats-server] 错误: 未找到 nats-server 进程，启动失败。"
    exit 1
fi

# ---------------------------------------------------------------------------
# 检查 exprep-server
# ---------------------------------------------------------------------------

PID=$(pgrep -f "exprep-server")
PID=$(printf '%s' "${PID}" | tr '\n' ' ' | tr -s ' ')

if [[ -n "${PID}" ]]; then
    echo "✅ [exprep-server] 进程检查: exprep-server 响应服务已成功启动并正在运行! (PID: ${PID})"
else
    echo "❌ [exprep-server] 错误: 未找到 exprep-server 进程，启动可能失败了。"
    echo "   原因分析: 可能是 exprep-server 找不到/没有执行权限。"
    exit 1
fi
