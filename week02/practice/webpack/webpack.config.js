const path = require('path');
const HtmlWebpackPlugin = require('html-webpack-plugin');

module.exports = {
  // 1. 设置开发模式，消除警告
  mode: 'development', 
  
  // 2. 入口文件
  entry: './src/main.js',
  
  // 3. 输出配置
  output: {
    path: path.resolve(__dirname, 'dist'),
    filename: 'bundle.js',
  },
  
  // 4. 解析配置
  resolve: {
    extensions: ['.js'],
  },
  
  // 5. 添加插件配置
  plugins: [
    new HtmlWebpackPlugin({
      template: './public/index.html', // 使用现有的HTML模板
      filename: 'index.html' // 生成的HTML文件名
    })
  ],
  
  // 6. 模块配置
  module: {
    // 加载器
    rules: [
      // 规则列表
      {
        test: /\.css$/i, // 匹配 .css 结尾的文件
        use: ["style-loader", "css-loader"], // 使用从后到前的加载器来解析 css 代码和插入到 DOM
      },
      {
        test: /\.less$/i, // 匹配 .less 结尾的文件
        use: ["style-loader", "css-loader", "less-loader"], // 使用从后到前的加载器来解析 less 代码和插入到 DOM
      },
      {
        // 针对资源模块（图片，字体文件，图标文件等）处理
        test: /\.(png|jpg|jpeg|gif)$/i,
        type: "asset", // 根据文件大小（8KB）小于：把文件转成 base64 打包进 js 文件中（减少网络请求次数）大于：文件复制到输出的目录下
        generator: {
          // 输出文件时，路径+名字
          filename: "assets/[hash][ext]"
        }
      },
    ],
  },
};