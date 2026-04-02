export const questions = [
  {
    id: 1,
    title: "HTML5 中 canvas 元素的用途是什么？",
    options: ["绘制图形", "播放音频", "用于存储数据", "显示视频"],
    correctAnswerIndex: 0,
  },
  {
    id: 2,
    title: "CSS 中，box-sizing 属性的作用是什么？",
    options: [
      "设置边框大小", 
      "设置盒模型的计算方式", 
      "控制元素的高度和宽度", 
      "控制元素的背景色"
    ],
    correctAnswerIndex: 1,
  },
  {
    id: 3,
    title: "在 JavaScript 中，let 和 var 的主要区别是什么？",
    options: [
      "let 具有块级作用域，var 具有函数级作用域",
      "let 是 ES6 的新特性，var 是 ES5 的旧特性",
      "let 可以重新声明，var 不能重新声明",
      "let 只能用于常量，var 可以用于变量"
    ],
    correctAnswerIndex: 0,
  },
  {
    id: 4,
    title: "在 React 中，useState 的主要作用是什么？",
    options: [
      "用来处理副作用，如发起网络请求",
      "为函数组件提供状态和修改状态的方法",
      "用于直接操作原生 DOM 元素",
      "用于配置页面的前端路由"
    ],
    correctAnswerIndex: 1, // 文档提到：useState 作用是为函数组件提供状态和修改状态的方法 [cite: 246]
  },
  {
    id: 5,
    title: "在 Redux 中，唯一可以修改全局状态（state）的途径是？",
    options: [
      "直接修改 state 对象",
      "调用组件的 setState 方法",
      "派发（dispatch）一个 action",
      "在 reducer 中发送异步网络请求"
    ],
    correctAnswerIndex: 2, // 文档提到：Redux 更新数据需要 store.dispatch(action) [cite: 1684]
  }
];