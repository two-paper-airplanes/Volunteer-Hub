import "./App.css";
import { useState } from "react";
import OrganisationDirectoryPage from "./pages/OrganisationDirectoryPage";
import LoginPage from "./pages/LoginPage";

function App() {
  const [page, setPage] = useState<"directory" | "login">("directory");
  const [isLoggedIn, setIsLoggedIn] = useState(false);

  if (page === "login") {
    return (
      <LoginPage
        onBack={() => setPage("directory")}
          onLoginSuccess={() => {
            setIsLoggedIn(true);
            setPage("directory");
          }}
      />
    );
  }

  return (
    <OrganisationDirectoryPage
      onLogin={() => setPage("login")}
      onSignUp={() => alert("Sign-up page coming soon")}
      isLoggedIn={isLoggedIn}
    />
  );
}

export default App;
