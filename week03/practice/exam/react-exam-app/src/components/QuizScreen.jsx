import { useState, useEffect } from "react";

export default function QuizScreen({ questions, setAppState, setScore }) {
  const [currentIndex, setCurrentIndex] = useState(0);
  const [timeLeft, setTimeLeft] = useState(15);
  const [selectedOption, setSelectedOption] = useState(null);
  
  // 新增状态：记录当前题目是否已经点击了“下一题/提交”
  const [isSubmitted, setIsSubmitted] = useState(false);

  const currentQuestion = questions[currentIndex];

  // ==========================================
  // 核心逻辑 1：提交、判定与延时切换
  // ==========================================
  const handleSubmit = () => {
    // 如果已经提交过了，防止重复点击
    if (isSubmitted) return;

    // 1. 锁定状态，触发 UI 渲染对错颜色
    setIsSubmitted(true);

    // 2. 判定得分
    if (selectedOption === currentQuestion.correctAnswerIndex) {
      setScore((prev) => prev + 1);
    }

    // 3. 延时 1 秒后，执行切换下一题的动作
    setTimeout(() => {
      if (currentIndex === questions.length - 1) {
        setAppState("result"); // 最后一题，进入结果页
      } else {
        // 进入下一题，重置所有状态
        setCurrentIndex((prev) => prev + 1);
        setSelectedOption(null);
        setIsSubmitted(false); // 恢复为未提交状态
        setTimeLeft(15);
      }
    }, 1000); // 1000 毫秒 = 1 秒
  };

  // ==========================================
  // 核心逻辑 2：倒计时处理
  // ==========================================
  useEffect(() => {
    // 如果已经提交了，或者时间到了，就停止倒计时
    if (isSubmitted) return;
    
    // 如果时间耗尽且未提交，自动触发提交
    if (timeLeft <= 0) {
      handleSubmit();
      return; 
    }

    const timer = setInterval(() => {
      setTimeLeft((prevTime) => prevTime - 1);
    }, 1000);

    return () => clearInterval(timer);
  // 注意：要把 isSubmitted 加入依赖，因为它变化时需要停止定时器
  }, [timeLeft, isSubmitted]); 

  // ==========================================
  // 核心逻辑 3：点击选项
  // ==========================================
  const handleOptionClick = (index) => {
    // 如果已经提交了（正在延时展示结果），就不允许再修改选项了
    if (isSubmitted) return; 
    setSelectedOption(index);
  };

  return (
    <div className="card quiz-card">
      <div className="quiz-header">
        <h3 className="quiz-title">考试小应用</h3>
        <div className="timer">
          <span className="timer-text">剩余时间</span> 
          <span className="timer-badge">{timeLeft.toString().padStart(2, '0')}</span>
        </div>
      </div>

      <h2 className="question-title">
        {currentIndex + 1}. {currentQuestion.title}
      </h2>

      <div className="options-list">
        {currentQuestion.options.map((option, index) => {
          let className = "option-btn ";

          // ==========================================
          // 核心逻辑 4：分阶段的 UI 渲染
          // ==========================================
          if (isSubmitted) {
            // 【提交后】：渲染对错（绿/红）
            if (index === currentQuestion.correctAnswerIndex) {
              className += "correct "; // 正确答案永远标绿
            } else if (index === selectedOption) {
              className += "wrong ";   // 选错了标红
            }
          } else {
            // 【提交前】：仅仅高亮用户当前选中的项（表示“我选了这个”）
            if (index === selectedOption) {
              className += "selected ";
            }
          }

          return (
            <button
              key={index}
              className={className}
              onClick={() => handleOptionClick(index)}
            >
              <span className="option-text">{option}</span>
              
              {/* 只有在提交后，才展示 ✅ ❌ 图标 */}
              {isSubmitted && index === currentQuestion.correctAnswerIndex && (
                <span className="icon-correct"> ✅</span>
              )}
              {isSubmitted && index === selectedOption && index !== currentQuestion.correctAnswerIndex && (
                <span className="icon-wrong"> ❌</span>
              )}
            </button>
          );
        })}
      </div>

      <div className="quiz-footer">
        <span className="progress">进度: {currentIndex + 1} / {questions.length}</span>
        <button 
          className="primary-btn next-btn" 
          onClick={handleSubmit}
          // 没选答案且时间没到，或者已经处于提交等待状态时，禁用按钮
          disabled={(selectedOption === null && timeLeft > 0) || isSubmitted} 
        >
          {currentIndex === questions.length - 1 ? "交卷" : "下一题"}
        </button>
      </div>
    </div>
  );
}