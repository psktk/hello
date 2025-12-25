package todo

type task struct {
	id    int
	title string
}

type Todo struct {
	tasks []task
}

func (t *Todo) List() []task {
	return t.tasks
}

func (t *Todo) Add(title string) {
	t.tasks = append(t.tasks, task{id: len(t.tasks), title: title})
}

func (t *Todo) Update(id int, title string) {
	t.tasks[id].title = title
}

func (t *Todo) Delete(id int) {
	newTasks := []task{}
	if id < len(t.tasks) {
		newTasks = append(newTasks, t.tasks[:id]...)
	}
	if id+1 < len(t.tasks) {
		newTasks = append(newTasks, t.tasks[id+1:]...)
	}
	t.tasks = newTasks
}
