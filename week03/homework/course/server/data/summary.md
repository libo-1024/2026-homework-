#  前端学习总结

## 一、前端基础

### 1.1 HTML+CSS+JS

- 一个页面：`html`负责骨架，`css`负责样式，`js`负责逻辑功能。

- 盒模型：每一个元素都是盒子， content --> padding --> border --> margin 。

- Tailwind CSS ：是原子化CSS框架，可以在html写类名代替手写style。

- DOM：文件对象模型，浏览器将HTML解析为一套树形对象模型，方便给JS获取、修改、删除元素等。

### 1.2 事件

- 事件：用户与浏览器页面交互触发的信号，JS监听执行对应的逻辑，实现交互。三要素：事件源 + 事件类型+处理函数 。
- 事件流：事件在 DOM 树中的传递过程，分为捕获、目标、冒泡三个阶段。
- 事件委托：利用事件冒泡机制，将事件监听绑定在父元素上，统一处理子元素触发的事件，减少事件绑定数量。
- 闭包：函数嵌套，内层函数访问了外层函数的局部变量，外层函数执行完变量不销毁。用处：私有变量，只能通过提供的方法改；保存状态，执行完/刷新不丢useState();定时器保存变量。

​       

## 二、Node与前端工程化

### 2.1 AJAX 局部更新

```js
// 1. 创建 AJAX 对象
const xhr = new XMLHttpRequest();
// 2. 指定请求地址和请求方式
xhr.open("get", "http://localhost:3000/responseData");
// 3. 发送请求
xhr.send();
// 4. 获取服务器与客户端的响应数据
xhr.onload = function() {
  console.log(xhr.responseText)
}
// 5. 可以通过 JSON.parse 对后端返回的数据进行反序列化
xhr.onload = function() {
  console.log(JSON.parse(xhr.responseText))
}
```

### 2.2 HTTP模块

HTTP 模块是 Node.js 内置模块，用于创建基础 Web 服务器，处理客户端的请求和响应。

```js
const http = require('http');

const server = http.createServer((req, res) => {
  res.setHeader('Content-Type', 'text/plain;charset=utf-8');
  res.end('Hello Node.js Server');
});

server.listen(3000, () => {
  console.log('服务运行在 http://localhost:3000');
});
```

### 2.3 Webpack 打包

Webpack 是前端工程化打包工具，负责合并、压缩、编译项目文件，让代码能在浏览器正常运行。

```js
const path = require('path');

module.exports = {
  entry: './src/index.js',
  output: {
    filename: 'bundle.js',
    path: path.resolve(__dirname, 'dist')
  },
  module: {
    rules: [
      { test: /\.css$/, use: ['style-loader', 'css-loader'] }
    ]
  }
};
```

### 三、React

### 3.1组件化思想

React 的核心理念是**组件化**。将 UI 拆分为独立的、可复用的组件，每个组件只关注自身的逻辑和渲染。

```js]
function Welcome({ name }) {
  return <h1>Hello, {name}</h1>;
}
```

### 3.2 组件通信

父传子用 props，子传父用回调函数，复杂场景用全局状态管理，实现组件间数据共享与交互。

```js
// 父传子（props）+ 子传父（回调函数）
function Parent() {
  const [msg, setMsg] = useState('父组件数据')
  return (
    <div>
      <Child msg={msg} onSend={setMsg} />
    </div>
  )
}

function Child({ msg, onSend }) {
  return <div>{msg}<button onClick={() => onSend('子组件传回')}>发送</button></div>
}
```

### 3.3 Hook

React Hooks 让函数组件也能拥有状态和生命周期：

- **useState** — 管理组件状态
- **useEffect** — 处理副作用（数据请求、订阅等）
- **useContext** — 跨组件共享数据
- **useRef** — 访问 DOM 或保存可变值
- **useMemo / useCallback** — 性能优化

### 3.4路由

使用 React Router 实现前端路由：

```js
import { BrowserRouter, Routes, Route } from 'react-router-dom';

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/about" element={<About />} />
      </Routes>
    </BrowserRouter>
  );
}
```

