import { useState, type FormEvent} from "react";

type LoginPageProps = {
	onBack: () => void;
	onLoginSuccess: () => void;
};

function LoginPage({ onBack, onLoginSuccess }: LoginPageProps) {
	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [alertText, setAlertText] = useState("");
	
	const onSubmitHandler = async (event: FormEvent<HTMLFormElement>) => { //needs to become asynchronous! this means function needs to pause and wait for smth
		event.preventDefault();

		const response = await fetch("http://localhost:8080/api/login", {
  			method: "POST",
  			headers: {
    				"Content-Type": "application/json",
  			},

  			body: JSON.stringify({
    				email,
    				password,
  			}),
		});

		const data = await response.json();

		if (data.success) {
			onLoginSuccess();
			return;
		}

		setAlertText(data.message);
  	};

	return (
		<main className="app">
			<form className="login-form" onSubmit={onSubmitHandler}>
				<h1>Volunteer Hub</h1>
				<input
					id="email"
					name="email"
					type="email"
					placeholder="Email"
					value={email}
					onChange={(event) => setEmail(event.target.value)}
				/>
        			<input
					id="password"
					name="password"
					type="password"
					placeholder="Password"
					value={password}
					onChange={(event) => setPassword(event.target.value)}
				/>
        			<button type="submit">Log in</button>
				<button type="button" onClick={onBack}>Back to organisations</button>
        			<p> {alertText} </p>
			</form>
		</main>
	)
}

export default LoginPage				
