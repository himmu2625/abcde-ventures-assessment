import { useAuth } from "../context/AuthContext";

function Header({ onCartClick, onOrdersClick, onCheckout }) {
  const { user, logout } = useAuth();

  return (
    <header className="header">
      <div className="header-content">
        <h1>Shopping Cart</h1>

        <div className="header-actions">
          <div className="user-info">
            <span>
              Welcome, {user?.username ? user.username : "Guest"}
            </span>
          </div>

          <button className="btn btn-secondary" onClick={onCartClick}>
            Cart
          </button>

          <button className="btn btn-secondary" onClick={onOrdersClick}>
            Order History
          </button>

          <button className="btn btn-success" onClick={onCheckout}>
            Checkout
          </button>

          <button className="btn btn-danger" onClick={logout}>
            Logout
          </button>
        </div>
      </div>
    </header>
  );
}

export default Header;
