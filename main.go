#!/bin/bash
# TMUX - TMUX session manager
# Create and manage TMUX sessions

SESSION="$2"

usage() {
    cat << 'EOF'
TMUX Session Manager
Usage: tmux <command> [session]

Commands:
  new <session>   Create new session
  attach <sess>   Attach to session
  kill <sess>     Kill session
  list            List sessions
  layouts         Save/restore layouts

Examples:
  tmux new myproject
  tmux attach myproject
  tmux layouts save myproject
EOF
}

tmux_new() {
    tmux new-session -d -s "$SESSION"
    echo "Created session: $SESSION"
}

tmux_attach() {
    tmux attach-session -t "$SESSION"
}

tmux_kill() {
    tmux kill-session -t "$SESSION"
    echo "Killed session: $SESSION"
}

tmux_list() {
    tmux list-sessions 2>/dev/null || echo "No sessions"
}

case "$1" in
    new)     tmux_new ;;
    attach)  tmux_attach ;;
    kill)    tmux_kill ;;
    list)    tmux_list ;;
    *)       usage ;;
esac
