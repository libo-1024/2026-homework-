// 增加 onExit 属性
export default function ResultScreen({ score, total, onRestart, onExit }) {
  return (
    <div className="card center-content">
      <div className="crown-icon">👑</div>
      <h2>您已完成考试!</h2>
      <p>恭喜! 🎉，你得了 <strong>{score}</strong> 分，共 {total} 分。</p>
      <div className="action-buttons">
        <button className="primary-btn" onClick={onRestart}>重新考试</button>
        {/* 在这里绑定 onExit 事件 */}
        <button className="outline-btn" onClick={onExit}>退出考试</button>
      </div>
    </div>
  );
}