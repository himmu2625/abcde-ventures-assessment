import { useState } from "react";
import { useAuth } from "../context/AuthContext";
import { userApi } from "../services/api";

function Login() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const { login } = useAuth();

  const handleSubmit = async (e) => {
    e.preventDefault();

    if (!username.trim() || !password.trim()) {
      window.alert("Please enter both username and password");
      return;
    }

    setLoading(true);
    try {
      const res = await userApi.login(username.trim(), password);
      // res expected to contain { token, user }
      login(res.user, res.token);
    } catch (err) {
      window.alert("Invalid username/password");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-container">
      <form className="login-form" onSubmit={handleSubmit}>
        <h2>Login to Shopping Cart</h2>

        <div className="form-group">
          <label htmlFor="username">Username</label>
          <input id="username" value={username} onChange={(e) => setUsername(e.target.value)} placeholder="Enter your username" disabled={loading} />
        </div>

        <div className="form-group">
          <label htmlFor="password">Password</label>
          <input id="password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="Enter your password" disabled={loading} />
        </div>

        <button className="btn btn-primary" type="submit" disabled={loading}>
          {loading ? "Logging in..." : "Login"}
        </button>

        <p style={{ marginTop: 20, textAlign: "center", color: "#666", fontSize: 14 }}>
          Test credentials: testuser / password123
        </p>
      </form>
    </div>
  );
}

export default Login;
