package domain

type Score struct {
	ID        int    `db:"id"`
	UserName  string `db:"user_name"`
	Average   int    `db:"average"`
	Best      int    `db:"best"`
	Worst     int    `db:"worst"`
	Mistakes  int    `db:"mistakes"`
	CreatedAt string `db:"created_at"`
}
