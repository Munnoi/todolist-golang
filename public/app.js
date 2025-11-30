const api = "http://localhost:8080/todos/";

async function loadTodos() {
  const res = await fetch(api);
  const data = await res.json();

  const list = document.getElementById("todo-list");
  list.innerHTML = "";

  data.forEach((todo) => {
    const li = document.createElement("li");
    if (todo.completed) {
      li.classList.add("completed");
    }

    li.innerHTML = `
            <span>${todo.title}</span>
            <div class="actions">
                <button class="icon-btn check" onclick="toggleTodo(${todo.id}, ${todo.completed})" title="Toggle Complete">
                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                        <polyline points="20 6 9 17 4 12"></polyline>
                    </svg>
                </button>
                <button class="icon-btn delete" onclick="deleteTodo(${todo.id})" title="Delete">
                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                        <polyline points="3 6 5 6 21 6"></polyline>
                        <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                    </svg>
                </button>
            </div>
        `;

    list.appendChild(li);
  });
}

async function createTodo() {
  const title = document.getElementById("todo-input").value;

  if (title.trim() === "") return;

  await fetch(api, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ title: title, completed: false }),
  });

  document.getElementById("todo-input").value = "";
  loadTodos();
}

async function toggleTodo(id, completed) {
  await fetch(api + id, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ completed: !completed }),
  });

  loadTodos();
}

async function deleteTodo(id) {
  await fetch(api + id, {
    method: "DELETE",
  });

  loadTodos();
}

// Load on start
loadTodos();
