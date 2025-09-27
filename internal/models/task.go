package models

type Task struct {
	ID         int
	Title      string
	Completed  bool
	Created_At string
	Updated_At string
	Priority   int
	Due_Date   string
}
