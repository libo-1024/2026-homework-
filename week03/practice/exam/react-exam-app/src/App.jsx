import { useState } from "react";
import StartScreen from "./components/StartScreen";
import QuizScreen from "./components/QuizScreen"; // 新增引入
import ResultScreen from "./components/ResultScreen";
import { questions } from "./data/questions";
import "./App.css";

export default function App() {
  const [appState, setAppState] = useState("start");
  const [score, setScore] = useState(0);

  return (
    <div className="app-wrapper">
      {appState === "start" && (
        <StartScreen onStart={() => setAppState("quiz")} />
      )}

      {appState === "quiz" && (
        // 替换为真实的考试组件，传递必要的 props
        <QuizScreen 
          questions={questions}
          setAppState={setAppState}
          setScore={setScore}
        />
      )}

      {appState === "result" && (
        <ResultScreen
          score={score}
          total={questions.length}
          onRestart={() => {
            setScore(0);
            setAppState("quiz"); // 重新考试：直接进入答题页
          }}
          onExit={() => {
            setScore(0);
            setAppState("start"); // 退出考试：回到最初的开始页
          }}
        />
      )}
    </div>
  );
}