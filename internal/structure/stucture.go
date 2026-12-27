package structure

type Task struct {
	ID    string `json:"id"`
	NAME  string `json:"name"`
	STATE string `json:"state"`
	DATE  string `json:"date"`
}

type State map[int]string
