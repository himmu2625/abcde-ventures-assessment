import { useState } from "react";

function ItemCard({ item, onAddToCart }) {
  const [loading, setLoading] = useState(false);

  const handleAdd = async () => {
    setLoading(true);
    try {
      await onAddToCart(item.id);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="item-card">
      <h3>{item.name}</h3>

      <p>{item.description || "No description available"}</p>

      <div className="price">
        Rs. {item.price.toFixed(2)}
      </div>

      <button
        className="add-btn"
        onClick={handleAdd}
        disabled={loading}
      >
        {loading ? "Adding..." : "Add to Cart"}
      </button>
    </div>
  );
}

export default ItemCard;
