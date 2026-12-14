#!/bin/sh
set -eu

cd "$(dirname "$0")"
font=${FONT:-$HOME/Library/Fonts/HackNerdFontMono-Regular.ttf}
session=loc-screenshots
esc=$(printf '\033')
work=$(mktemp -d)
trap 'rm -rf "$work"; tmux kill-session -t "$session" 2>/dev/null || true' EXIT

for tool in tmux freeze loc; do
	command -v "$tool" >/dev/null || { echo "screenshots: $tool is not installed" >&2; exit 1; }
done
[ -f "$font" ] || { echo "screenshots: font $font not found; set FONT=/path/to/mono.ttf" >&2; exit 1; }

shot() {
	name=$1 columns=$2 rows=$3 mode=$4 command=$5 keys=$6
	run_cmd=$command
	if [ "$mode" = cli ]; then
		run_cmd="$command 2>/dev/null"
	fi
	tmux new-session -d -s "$session" -x "$columns" -y "$rows" "$run_cmd; sleep 600"
	tries=0
	until tmux capture-pane -t "$session" -p | grep -qE '^ *Total | tests *$'; do
		tries=$((tries + 1))
		[ "$tries" -lt 300 ] || { echo "screenshots: $command did not finish" >&2; exit 1; }
		sleep 0.2
	done
	for key in $keys; do
		tmux send-keys -t "$session" "$key"
		sleep 0.3
	done
	{
		case $mode in
		cli)
			printf '%s[38;2;120;120;120m$%s[0m %s\n\n' "$esc" "$esc" "$command"
			tmux capture-pane -t "$session" -p -e
			;;
		fullscreen) tmux capture-pane -t "$session" -p -e -N ;;
		esac
	} | sed "s/${esc}\[39m/${esc}[38;2;196;196;196m/g" |
		awk '{ line[NR] = $0 } NF { last = NR } END { for (i = 1; i <= last; i++) print line[i] }' >"$work/$name.ansi"
	tmux kill-session -t "$session"
	freeze --execute "cat $work/$name.ansi" --window --padding 20,32 --margin 0 \
		--font.file "$font" --font.family "Hack Nerd Font Mono" --font.size 14 --line-height 1.3 \
		--output "$name.png" </dev/null
}

shot loc 100 40 cli "loc junegunn/fzf" ""
shot dirs-top 130 60 cli "loc junegunn/fzf --dirs --sort=complexity --top=5" ""
shot tui 104 26 fullscreen "loc --tui junegunn/fzf" "2 Down"
