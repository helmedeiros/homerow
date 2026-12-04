Output docs/demo/code.gif

Set Shell "bash"
Set FontSize 16
Set Width 900
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 150ms
Set Height 540

Hide
Type "make build >/dev/null && export PS1= HOMEROW_DATA=$(mktemp -d)/progress.json && clear && ./bin/homerow"
Enter
Wait+Screen /enter start/
Right 7
Down 3
Show
Sleep 2s
Enter
Sleep 3.5s
Type "func add(a, b int) int {"
Enter
Sleep 1s
Type "retrun"
Sleep 1s
Backspace 4
Type "turn a + b"
Enter
Sleep 700ms
Type "}"
Sleep 2s
Hide
Escape
Sleep 500ms
Type "q"
Sleep 500ms
