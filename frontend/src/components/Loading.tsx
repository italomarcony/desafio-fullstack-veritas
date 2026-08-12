function Loading() {
  return (
    <div className="loading" role="status" aria-live="polite">
      <span className="spinner" aria-hidden="true" />
      <p>Carregando tarefas...</p>
    </div>
  );
}

export default Loading;