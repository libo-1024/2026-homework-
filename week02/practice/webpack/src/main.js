import './less/index.less'
// 这里只是引入代码内容让 Webpack 处理，不需定义接收变量在 JS 代码中继续使用
import './css/index.css'
import imgObj from "./assets/logo.jpg";
document.querySelector(".logo-img").src = imgObj;
import { checkUserName, checkPassWord } from "./utils/check";

document.querySelector(".login-btn").addEventListener("click", () => {
  const username = document.querySelector(".username").value;
  const password = document.querySelector(".password").value;

  if (!checkUserName(username)) {
    alert("用户名长度要大于等于8位");
    return;
  } else if (!checkPassWord(password)) {
    alert("密码长度要求大于等于6位");
    return;
  }

  console.log("用户名和密码长度符合要求");
});