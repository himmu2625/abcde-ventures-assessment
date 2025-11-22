import { useState, useEffect } from "react";
import { useAuth } from "../context/AuthContext";
import { itemsApi, cartApi, ordersApi } from "../services/api";
import Header from "../components/Header";
import ItemCard from "../components/ItemCard";
import Modal from "../components/Modal";
import Toast from "../components/Toast";
import Loading from "../components/Loading";

function Items() {
  const { user } = useAuth();

  const [items, setItems] = useState([]);
  const [loadingItems, setLoadingItems] = useState(true);
  const [error, setError] = useState(null);

  // Modal & UI state
  const [cartModalOpen, setCartModalOpen] = useState(false);
  const [ordersModalOpen, setOrdersModalOpen] = useState(false);
  const [orderDetailModalOpen, setOrderDetailModalOpen] = useState(false);

  const [cartData, setCartData] = useState(null);
  const [ordersData, setOrdersData] = useState([]);
  const [selectedOrder, setSelectedOrder] = useState(null);

  const [toast, setToast] = useState({ message: "", type: "success" });

  useEffect(() => {
    fetchItems();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const fetchItems = async () => {
    setLoadingItems(true);
    try {
      const res = await itemsApi.list();
      setItems(res.items || []);
      setError(null);
    } catch (err) {
      setError(err.message || "Failed to load items");
      window.alert("Failed to load items: " + (err.message || err));
    } finally {
      setLoadingItems(false);
    }
  };

  const handleAddToCart = async (itemId) => {
    try {
      await cartApi.addItem(itemId, 1);
      setToast({ message: "Item added to cart", type: "success" });
    } catch (err) {
      window.alert("Failed to add item to cart: " + (err.message || err));
    }
  };

  const handleViewCart = async () => {
    try {
      const res = await cartApi.list();
      const carts = res.carts || [];
      const myCart = carts.find((c) => c.user_id === user?.id);

      if (myCart && myCart.items && myCart.items.length > 0) {
        setCartData(myCart);
        setCartModalOpen(true);
      } else if (myCart) {
        // Cart exists but empty
        window.alert(`Cart ID: ${myCart.id}\nNo items in cart.`);
      } else {
        window.alert("Your cart is empty.");
      }
    } catch (err) {
      window.alert("Failed to load cart: " + (err.message || err));
    }
  };

  const handleViewOrders = async () => {
    try {
      const res = await ordersApi.list();
      const all = res.orders || [];
      const mine = all.filter((o) => o.user_id === user?.id);
      setOrdersData(mine);
      setOrdersModalOpen(true);
    } catch (err) {
      window.alert("Failed to load orders: " + (err.message || err));
    }
  };

  const handleViewOrderDetails = (order) => {
    setSelectedOrder(order);
    setOrderDetailModalOpen(true);
  };

  const handleCheckout = async () => {
    try {
      const res = await ordersApi.create();
      setToast({ message: "Order successful", type: "success" });
      // show order id to user
      window.alert("Order successful! Order ID: " + res.id);
    } catch (err) {
      const msg = (err && err.message) || "";
      if (msg.toLowerCase().includes("empty")) {
        window.alert("Your cart is empty. Add items before checkout.");
      } else {
        window.alert("Failed to create order: " + msg);
      }
    }
  };

  const getCartTotal = () => {
    if (!cartData || !cartData.items) return 0;
    return cartData.items.reduce((sum, ci) => {
      const price = ci.item?.price || 0;
      return sum + price * (ci.quantity || 0);
    }, 0);
  };

  if (loadingItems) {
    return (
      <>
        <Header onCartClick={handleViewCart} onOrdersClick={handleViewOrders} onCheckout={handleCheckout} />
        <Loading />
      </>
    );
  }

  if (error) {
    return (
      <>
        <Header onCartClick={handleViewCart} onOrdersClick={handleViewOrders} onCheckout={handleCheckout} />
        <div className="container">
          <div className="empty-message">
            <p>Error loading items. Please try again.</p>
            <button className="btn btn-primary" onClick={fetchItems}>
              Retry
            </button>
          </div>
        </div>
      </>
    );
  }

  return (
    <>
      <Header onCartClick={handleViewCart} onOrdersClick={handleViewOrders} onCheckout={handleCheckout} />

      <div className="items-grid">
        {items.length === 0 ? (
          <div className="empty-message">
            <p>No items available.</p>
          </div>
        ) : (
          items.map((item) => <ItemCard key={item.id} item={item} onAddToCart={handleAddToCart} />)
        )}
      </div>

      {/* Cart Modal */}
      <Modal isOpen={cartModalOpen} onClose={() => setCartModalOpen(false)} title="Your Cart">
        {cartData && cartData.items && cartData.items.length > 0 ? (
          <>
            <p style={{ marginBottom: 10, color: "#666" }}>Cart ID: {cartData.id}</p>
            {cartData.items.map((ci) => (
              <div key={ci.id} className="list-item">
                <strong>{ci.item?.name || "Unknown item"}</strong>
                <br />
                <small style={{ color: "#666" }}>Item ID: {ci.item_id}</small>
                <br />
                <span>Quantity: {ci.quantity}</span>
                <br />
                <span style={{ color: "#667eea", fontWeight: "bold" }}>
                  Price: Rs. {(ci.item?.price || 0).toFixed(2)}
                </span>
                <br />
                <span style={{ color: "#28a745" }}>
                  Subtotal: Rs. {((ci.item?.price || 0) * (ci.quantity || 0)).toFixed(2)}
                </span>
              </div>
            ))}
            <div style={{ borderTop: "2px solid #667eea", marginTop: 15, paddingTop: 15, textAlign: "right", fontWeight: "bold" }}>
              Total: Rs. {getCartTotal().toFixed(2)}
            </div>
          </>
        ) : (
          <div className="empty-message">Your cart is empty.</div>
        )}
      </Modal>

      {/* Orders Modal */}
      <Modal isOpen={ordersModalOpen} onClose={() => setOrdersModalOpen(false)} title="Order History">
        {ordersData && ordersData.length > 0 ? (
          ordersData.map((order) => (
            <div key={order.id} className="list-item order-item">
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                <div>
                  <strong>Order #{order.id}</strong>
                  <br />
                  <small style={{ color: "#666" }}>{new Date(order.created_at).toLocaleString("en-IN")}</small>
                  <br />
                  <span style={{ color: "#667eea", fontWeight: "bold" }}>Total: Rs. {(order.total || 0).toFixed(2)}</span>
                  <br />
                  <span style={{ color: order.status === "completed" ? "#28a745" : "#ffc107", textTransform: "capitalize" }}>
                    Status: {order.status}
                  </span>
                </div>
                <button className="btn btn-secondary" onClick={() => handleViewOrderDetails(order)}>
                  View Details
                </button>
              </div>
            </div>
          ))
        ) : (
          <div className="empty-message">No orders found.</div>
        )}
      </Modal>

      {/* Order Details Modal */}
      <Modal isOpen={orderDetailModalOpen} onClose={() => setOrderDetailModalOpen(false)} title={`Order #${selectedOrder?.id} Details`}>
        {selectedOrder ? (
          <>
            <div style={{ marginBottom: 20, padding: 15, background: "#f8f9fa", borderRadius: 8 }}>
              <p><strong>Order ID:</strong> {selectedOrder.id}</p>
              <p><strong>Cart ID:</strong> {selectedOrder.cart_id}</p>
              <p><strong>User ID:</strong> {selectedOrder.user_id}</p>
              <p><strong>Status:</strong> <span style={{ color: selectedOrder.status === "completed" ? "#28a745" : "#ffc107" }}>{selectedOrder.status}</span></p>
              <p><strong>Date:</strong> {new Date(selectedOrder.created_at).toLocaleString("en-IN")}</p>
            </div>

            <h4 style={{ marginBottom: 10 }}>Items Ordered</h4>

            {selectedOrder.items && selectedOrder.items.length > 0 ? (
              selectedOrder.items.map((it, idx) => (
                <div key={idx} className="list-item" style={{ marginBottom: 10 }}>
                  <strong>{it.name}</strong>
                  <br />
                  <small style={{ color: "#666" }}>Item ID: {it.item_id}</small>
                  <br />
                  <span>Quantity: {it.quantity}</span>
                  <br />
                  <span>Unit Price: Rs. {(it.price || 0).toFixed(2)}</span>
                  <br />
                  <span style={{ color: "#28a745", fontWeight: "bold" }}>Subtotal: Rs. {(it.subtotal || (it.price * it.quantity)).toFixed(2)}</span>
                </div>
              ))
            ) : (
              <p style={{ color: "#666" }}>No item details available.</p>
            )}

            <div style={{ borderTop: "2px solid #667eea", marginTop: 15, paddingTop: 15, textAlign: "right", fontSize: 18, fontWeight: "bold" }}>
              Grand Total: Rs. {(selectedOrder.total || 0).toFixed(2)}
            </div>
          </>
        ) : (
          <p>No order selected.</p>
        )}
      </Modal>

      <Toast message={toast.message} type={toast.type} onClose={() => setToast({ message: "", type: "success" })} />
    </>
  );
}

export default Items;
