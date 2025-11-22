function Modal({ isOpen, onClose, title, children }) {
  if (!isOpen) return null;

  const stopPropagation = (e) => e.stopPropagation();

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={stopPropagation}>
        <button className="modal-close" onClick={onClose}>
          &times;
        </button>

        <h2>{title}</h2>
        {children}
      </div>
    </div>
  );
}

export default Modal;
