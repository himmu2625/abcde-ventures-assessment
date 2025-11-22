// API base URL - uses Vite env or defaults to localhost
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080";

/**
 * apiRequest - wrapper around fetch to handle JSON responses and errors.
 * Automatically includes Authorization header if token is present in localStorage.
 */
async function apiRequest(endpoint, options = {}) {
  const token = localStorage.getItem("token");

  const headers = {
    "Content-Type": "application/json",
    ...(options.headers || {}),
  };

  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers,
  });

  // Attempt to parse JSON, but be tolerant if body is empty
  const text = await res.text();
  const data = text ? JSON.parse(text) : {};

  if (!res.ok) {
    // Standardize error message
    const message = data.message || data.error || res.statusText || "Request failed";
    const err = new Error(message);
    err.status = res.status;
    throw err;
  }

  return data;
}

/* User API */
export const userApi = {
  create: async (username, password) => {
    return apiRequest("/users", { method: "POST", body: JSON.stringify({ username, password }) });
  },

  login: async (username, password) => {
    return apiRequest("/users/login", { method: "POST", body: JSON.stringify({ username, password }) });
  },
};

/* Items API */
export const itemsApi = {
  list: async () => apiRequest("/items"),
  create: async (name, description, price) => apiRequest("/items", { method: "POST", body: JSON.stringify({ name, description, price }) }),
};

/* Cart API */
export const cartApi = {
  list: async () => apiRequest("/carts"),
  addItem: async (itemId, quantity = 1) => apiRequest("/carts", { method: "POST", body: JSON.stringify({ item_id: itemId, quantity }) }),
};

/* Orders API */
export const ordersApi = {
  list: async () => apiRequest("/orders"),
  create: async () => apiRequest("/orders", { method: "POST" }),
};

export default { userApi, itemsApi, cartApi, ordersApi };
