package tasks

type Store struct {
	items  []Task
	nextID int
}

func NewStore() *Store {
	return &Store{nextID: 1}
}

func (store *Store) Add(title string) Task {
	task := NewTask(store.nextID, title)
	store.items = append(store.items, task)
	store.nextID++
	return task
}

func (store *Store) List() []Task {
	return store.items
}
