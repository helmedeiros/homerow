package content_test

import (
	"testing"

	"github.com/helmedeiros/homerow/internal/adapters/content"
	"github.com/helmedeiros/homerow/internal/domain/curriculum"
)

func TestSQLIsTheTenthModule(t *testing.T) {
	m := content.Course().Modules[9]

	if m.Number != 10 || m.Title != "SQL" || m.Lessons[0].Number != 259 || m.Lessons[0].Kind != curriculum.Intro {
		t.Fatalf("module = %d %q starting at %d", m.Number, m.Title, m.Lessons[0].Number)
	}
}

func TestSQLSelectWhereOrderAndLimit(t *testing.T) {
	teaches(t, map[int]string{
		260: "SELECT name, email\nFROM users;", 261: "WHERE country = 'PT';", 262: "IN ('new', 'paid')",
		263: "ORDER BY score DESC\nLIMIT 10;", 264: "LIKE '%@example.com'",
	})
}

func TestSQLJoinsGroupByAndHaving(t *testing.T) {
	teaches(t, map[int]string{
		265: "JOIN users u ON u.id = o.user_id;", 266: "LEFT JOIN orders o", 267: "GROUP BY country;", 268: "HAVING COUNT(*) > 5",
	})
}

func TestSQLInsertUpdateDeleteAndCreateTable(t *testing.T) {
	teaches(t, map[int]string{
		269: "VALUES ('go'), ('sql'), ('shell');", 270: "SET active = false", 271: "BEGIN;\nUPDATE accounts",
		272: "id SERIAL PRIMARY KEY,",
	})
}
