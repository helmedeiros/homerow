package content

import "github.com/helmedeiros/homerow/internal/domain/curriculum"

func Shell() curriculum.Module {
	return curriculum.Module{Number: 9, Title: "Shell", Lessons: shellLessons()}
}

func shellLessons() []curriculum.Lesson {
	return []curriculum.Lesson{
		{Number: 241, Title: "Typing shell", Kind: curriculum.Intro, Pages: shellPages},
		code(242, "Variables",
			"Assign with name=value and no spaces around the =. Read a variable with $name, and wrap it in double quotes so spaces in the value stay together.",
			"name=\"homerow\"\necho \"hello $name\"",
			"dir=\"$HOME/projects\"\ncd \"$dir\"",
		),
		code(243, "Quoting",
			"Double quotes expand variables and keep the value in one piece. Single quotes keep every character as written, so nothing inside them expands.",
			"echo \"home is $HOME\"\necho 'home is $HOME'",
			"msg=\"it's done\"\necho \"$msg\"",
		),
		code(244, "Flags",
			"Short flags start with one dash and can be grouped, as in -la. Long flags use two dashes and read better in scripts that others will keep.",
			"ls -la\ngrep -rn \"TODO\" .\ngit log --oneline -5",
			"curl --silent --fail --output out.json \"$url\"",
		),
		code(245, "Exit codes, && and ||",
			"Every command exits with a status, zero for success. && runs the next command only on success, || only on failure, and $? holds the last status.",
			"make test && git push",
			"cd \"$dir\" || exit 1",
			"grep -q main go.mod\necho $?",
		),
		code(246, "Practice: a safe script",
			"A short script that sets variables, quotes them and passes flags. set -euo pipefail stops the script at the first command that fails.",
			"#!/usr/bin/env bash\nset -euo pipefail\nout=\"${1:-build}\"\nmkdir -p \"$out\"",
		),
		code(247, "Pipes",
			"A pipe sends one command's output into the next command's input. Small tools joined by pipes answer questions no single tool can.",
			"ps aux | grep homerow",
			"sort words.txt | uniq -c | sort -rn | head -5",
		),
		code(248, "Redirects",
			"> writes output to a file and replaces it, >> appends and < reads a file as input. 2> sends errors elsewhere, and 2>&1 joins them with the output.",
			"go test ./... > test.log 2>&1",
			"echo \"done\" >> run.log",
			"wc -l < words.txt",
		),
		code(249, "Command substitution",
			"$(command) runs a command and puts its output in its place, so you can keep it in a variable or pass it on. Quote it to keep spaces and new lines.",
			"today=\"$(date +%F)\"\nbranch=\"$(git branch --show-current)\"",
			"echo \"$(wc -l < words.txt) words\"",
		),
		code(250, "Practice: pipelines",
			"Pipes, redirects and substitution together. Each line answers one question and keeps the answer for later.",
			"count=\"$(grep -c error app.log)\"\necho \"$count errors\" >> report.txt",
			"git log --format=%an | sort | uniq -c | sort -rn",
		),
	}
}

var shellPages = []string{
	"The shell is where you run, join and automate the tools you use every day. Each lesson shows one shell pattern, says when to use it, and asks you to type it exactly as written.",
	"Shell code is full of the keys you learned for punctuation: $ and quotes for variables, | and > to join and redirect, and [[ ]] for tests. Enter ends each line, and the indentation is typed for you.",
	"Quote your variables, stop on the first error and keep scripts short. The snippets here follow those habits, so they are safe to copy into your own scripts.",
}
