package content

import "github.com/helmedeiros/homerow/internal/domain/curriculum"

func SQL() curriculum.Module {
	return curriculum.Module{Number: 10, Title: "SQL", Lessons: sqlLessons()}
}

func sqlLessons() []curriculum.Lesson {
	return []curriculum.Lesson{
		{Number: 259, Title: "Typing SQL", Kind: curriculum.Intro, Pages: sqlPages},
		code(260, "SELECT and FROM",
			"SELECT picks the columns and FROM names the table. Keywords go in capitals and names in lower case, so a query reads at a glance.",
			"SELECT name, email\nFROM users;",
			"SELECT id, total\nFROM orders;",
		),
		code(261, "WHERE",
			"WHERE keeps the rows that pass a condition. Text goes in single quotes, and a single = compares two values.",
			"SELECT name\nFROM users\nWHERE country = 'PT';",
			"SELECT id, total\nFROM orders\nWHERE total >= 100;",
		),
		code(262, "AND, OR and IN",
			"AND and OR join conditions, and brackets make the order clear. IN matches any value in a list, and IS NULL finds missing values.",
			"SELECT name\nFROM users\nWHERE active AND (age < 18 OR age > 65);",
			"SELECT id\nFROM orders\nWHERE status IN ('new', 'paid');",
			"SELECT name\nFROM users\nWHERE email IS NULL;",
		),
		code(263, "ORDER BY and LIMIT",
			"ORDER BY sorts the rows, smallest first unless you add DESC. LIMIT keeps only the first few rows, as in a top ten.",
			"SELECT name, score\nFROM players\nORDER BY score DESC\nLIMIT 10;",
			"SELECT title\nFROM posts\nORDER BY created_at DESC, id;",
		),
		code(264, "Practice: queries",
			"Filters, sorting and limits together. LIKE matches a pattern, where % stands for any run of characters.",
			"SELECT name, email\nFROM users\nWHERE email LIKE '%@example.com'\nORDER BY name\nLIMIT 20;",
		),
		code(265, "Inner joins",
			"JOIN pairs rows from two tables on a condition and keeps only the pairs that match. Short aliases keep long queries readable.",
			"SELECT o.id, u.name\nFROM orders o\nJOIN users u ON u.id = o.user_id;",
		),
		code(266, "Left joins",
			"LEFT JOIN keeps every row from the first table, with NULL where the second has no match. It is how you find what is missing.",
			"SELECT u.name\nFROM users u\nLEFT JOIN orders o ON o.user_id = u.id\nWHERE o.id IS NULL;",
		),
		code(267, "GROUP BY",
			"GROUP BY folds the rows that share a value into one. COUNT, SUM, AVG, MIN and MAX then work on each group.",
			"SELECT country, COUNT(*)\nFROM users\nGROUP BY country;",
			"SELECT user_id, SUM(total) AS spent\nFROM orders\nGROUP BY user_id;",
		),
		code(268, "HAVING",
			"WHERE filters rows before they are grouped, and HAVING filters the groups after. Use HAVING for a condition on COUNT or SUM.",
			"SELECT user_id, COUNT(*) AS n\nFROM orders\nGROUP BY user_id\nHAVING COUNT(*) > 5\nORDER BY n DESC;",
		),
	}
}

var sqlPages = []string{
	"SQL is how you ask a database a question, and how you change what it holds. Each lesson shows one query pattern, says when to use it, and asks you to type it exactly as written.",
	"Keywords are written in capitals, so the shift keys work hard here. Commas split columns, single quotes hold text and a semicolon ends each statement. Enter ends each line, and the indentation is typed for you.",
	"Name the columns you need, check your WHERE before you change anything and wrap changes that belong together in a transaction. The queries here follow those habits.",
}
