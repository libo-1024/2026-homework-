export default function StartScreen({ onStart }) {
  return (
    <div className="card center-content">
      <button className="primary-btn large-btn" onClick={onStart}>
        开始考试
      </button>
    </div>
  );
}