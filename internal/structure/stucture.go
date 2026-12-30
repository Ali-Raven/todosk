package structure

type Task struct {
	ID    string `json:"id"`
	NAME  string `json:"name"`
	STATE string `json:"state"`
	DATE  string `json:"date"`
}

type Tasks struct {
	TASKS []Task `json:"tasks"`
}
type State map[int]string
