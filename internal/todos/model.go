package todos

import "time"
type Todo struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
	CreatedAt time.Time	`json:"created_at"`
}