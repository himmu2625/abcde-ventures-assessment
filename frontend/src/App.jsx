import { useAuth } from "./context/AuthContext";
import Login from "./pages/Login";
import Items from "./pages/Items";
import Loading from "./components/Loading";

function App() {
  const { isAuthenticated, loading } = useAuth();

  // Display a centered loading indicator while auth state initializes
  if (loading) {
    return (
      <div
        style={{
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
          minHeight: "100vh",
        }}
      >
        <Loading />
      </div>
    );
  }

  // If the user is not logged in, show the login screen
  if (!isAuthenticated()) {
    return <Login />;
  }

  // Once authenticated, show main application
  return <Items />;
}

export default App;
