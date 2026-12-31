import "./App.css";
import { useState } from "react";
import OrganisationDirectoryPage from "./pages/OrganisationDirectoryPage";
import LoginPage from "./pages/LoginPage";
import SignUpPage from "./pages/SignUpPage";

function App() {
  const [page, setPage] = useState<"directory" | "login" | "signup">("directory");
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

  if (page === "signup") {
    return (
      <SignUpPage
        onBack={() => setPage("directory")}
        onSignUpSuccess={() => {
          setIsLoggedIn(true);
          setPage("directory");
        }}
      />
    );
  }

  return (
    <OrganisationDirectoryPage
      onLogin={() => setPage("login")}
      onSignUp={() => setPage("signup")}
      isLoggedIn={isLoggedIn}
    />
  );
}

export default App;
