import type { Organisation } from "../types/organisation";
import { useState, useEffect } from "react";
import OrganisationCard from "../components/OrganisationCard";
import "../App.css";

type OrganisationDirectoryPageProps = {
	onLogin: () => void;
	onSignUp: () => void;
	isLoggedIn: boolean;
};

function OrganisationDirectoryPage({
	onLogin,
	onSignUp,
	isLoggedIn,
}: OrganisationDirectoryPageProps) {
	const [organisations, setOrganisations] = useState<Organisation[]>([]);
	const [isLoading, setIsLoading] = useState(true);
	const [error, setError] = useState("");

	useEffect(() => {
  		const fetchOrganisations = async () => {
    			try {
      				const response = await fetch("http://localhost:8080/api/organisations");

      				if (!response.ok) {
        				throw new Error("Failed to fetch organisations");
      				}

      				const data: Organisation[] = await response.json();
      				setOrganisations(data);
    			} catch {
      				setError("Unable to load organisations");
    			} finally {
      				setIsLoading(false);
    			}
  		};

  		fetchOrganisations();
	}, []);

	if (isLoading) {
  		return <p>Loading organisations...</p>;
	}

	if (error) {
  		return <p>{error}</p>;
	}

	return (
		<main>
			<header className="directory-header">
				<h1>Volunteer Hub</h1>
				{!isLoggedIn && (
					<nav className="account-actions" aria-label="Account actions">
						<button type="button" onClick={onLogin}>Log in</button>
						<button type="button" onClick={onSignUp}>Not a member? Sign up!</button>
					</nav>
				)}
				{isLoggedIn && (
					<i className="fi fi-rr-circle-user user-icon" aria-label="Logged-in user" />
				)}
			</header>
			<h3>Organisations</h3>
			<div className="organisation-list">
				{organisations.map((organisation) => (
  					<OrganisationCard
    						key={organisation.id}
    						organisation={organisation}
					/>
				))}
			</div>
		</main>
	);
}

export default OrganisationDirectoryPage;
