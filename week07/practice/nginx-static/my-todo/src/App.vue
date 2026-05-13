<template>
  <div class="todo-app">
    <h1>简易 To Do List</h1>
    <input 
      v-model="newTask" 
      @keyup.enter="addTodo" 
      placeholder="输入待办事项，按回车添加" 
    />
    
    <ul>
      <li v-for="(todo, index) in todos" :key="index">
        {{ todo }}
        <button @click="removeTodo(index)">删除</button>
      </li>
    </ul>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'

// 响应式状态
const newTask = ref('')
const todos = ref([])

// 1. 初始化时，从浏览器的 localStorage 读取数据
onMounted(() => {
  const savedTodos = localStorage.getItem('todo-list')
  if (savedTodos) {
    todos.value = JSON.parse(savedTodos)
  }
})

// 2. 监听 todos 数组的变化，一旦改变，就立刻同步到 localStorage
// 这就解决了作业中“刷新不丢失”的要求
watch(todos, (newVal) => {
  localStorage.setItem('todo-list', JSON.stringify(newVal))
}, { deep: true })

// 动作：添加待办
const addTodo = () => {
  if (newTask.value.trim() !== '') {
    todos.value.push(newTask.value.trim())
    newTask.value = '' // 清空输入框
  }
}

// 动作：删除待办
const removeTodo = (index) => {
  todos.value.splice(index, 1)
}
</script>