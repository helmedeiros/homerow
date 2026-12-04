Output docs/demo/stats.gif

Set Shell "bash"
Set FontSize 16
Set Width 900
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 150ms
Set Height 900
Set TypingSpeed 90ms

Hide
Type "make build >/dev/null && export PS1='$ ' PATH=$PWD/bin:$PATH HOMEROW_DATA=$(mktemp -d)/progress.json && cp docs/demo/stats.json $HOMEROW_DATA && clear"
Enter
Sleep 2s
Show
Sleep 1s
Type "homerow stats"
Sleep 500ms
Enter
Sleep 6s
