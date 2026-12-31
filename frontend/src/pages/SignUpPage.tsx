import { useState, type FormEvent } from "react";

type SignUpPageProps = {
  onBack: () => void;
  onSignUpSuccess: () => void;
};

function SignUpPage({ onBack, onSignUpSuccess }: SignUpPageProps) {
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [message, setMessage] = useState("");

  const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    if (password !== confirmPassword) {
      setMessage("Passwords do not match");
      return;
    }

    try {
      const response = await fetch("http://localhost:8080/api/register", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          display_name: displayName,
          email,
          password,
        }),
      });

      const data = await response.json();

      if (data.success) {
        onSignUpSuccess();
        return;
      }

      setMessage(data.message);
    } catch {
      setMessage("Unable to connect to the server");
    }
  };

  return (
    <main className="app">
      <form className="login-form" onSubmit={onSubmit}>
        <h1>Create an account</h1>

        <input
          type="text"
          placeholder="Display name"
          value={displayName}
          onChange={(event) => setDisplayName(event.target.value)}
          required
        />

        <input
          type="email"
          placeholder="Email"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
          required
        />

        <input
          type="password"
          placeholder="Password"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          required
        />

        <input
          type="password"
          placeholder="Confirm password"
          value={confirmPassword}
          onChange={(event) => setConfirmPassword(event.target.value)}
          required
        />

        <button type="submit">Create account</button>
        <button type="button" onClick={onBack}>Back to organisations</button>
        <p>{message}</p>
      </form>
    </main>
  );
}

export default SignUpPage;
