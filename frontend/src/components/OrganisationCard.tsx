import type { Organisation } from "../types/organisation";
import "../App.css";

type OrganisationCardProps = {
  organisation: Organisation;
};

function OrganisationCard({ organisation }: OrganisationCardProps) {
  return (
    <article className="organisation-card">
      <h2>{organisation.name}</h2>
      <p className="cause-area">{organisation.cause_area}</p>
      <p>{organisation.description}</p>
      <p className="location">{organisation.location}</p>
      <button type="button" className="details-button">View details</button>

      {organisation.application_url && (
  		<a
    			href={organisation.application_url}
    			target="_blank" //opens new tab
    			rel="noreferrer"
			className="apply-link"
  		> Apply / Learn more </a>
	)}
    </article>
  );
}

export default OrganisationCard;
