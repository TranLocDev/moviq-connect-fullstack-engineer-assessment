package service

import (
	"fmt"

	"seats/internal/mailer"
	"seats/internal/model"
)

func eventLine(ev model.Event) string {
	return fmt.Sprintf("%s\n%s", ev.Title, ev.StartsAt.UTC().Format("Mon, 02 Jan 2006 15:04 UTC"))
}

func (s *Service) confirmEmail(ev model.Event, name, email, token string) mailer.Message {
	return mailer.Message{
		To:      email,
		Subject: "Confirm your registration: " + ev.Title,
		Body: fmt.Sprintf(`Hi %s,

Please confirm your email to get your place for:

%s

%s/verify/%s

You do not hold a place until you confirm. This link expires in 24 hours.
If you did not sign up, ignore this email.
`, name, eventLine(ev), s.baseURL, token),
	}
}

func (s *Service) queuedEmail(ev model.Event, reg model.Registration, position int, track string) mailer.Message {
	status := "You have a seat."
	subject := "You're in: " + ev.Title
	if reg.Status == model.StatusWaitlisted {
		status = fmt.Sprintf("The event is full. You are #%d on the waitlist. If a seat frees up, you get it automatically and we will email you.", position)
		subject = "You're on the waitlist: " + ev.Title
	}
	return mailer.Message{
		To:      reg.Email,
		Subject: subject,
		Body: fmt.Sprintf(`Hi %s,

%s

%s

View or cancel your place (keep this link private):
%s/r/%s
`, reg.Name, status, eventLine(ev), s.baseURL, track),
	}
}

func (s *Service) promotedEmail(ev model.Event, reg model.Registration) mailer.Message {
	return mailer.Message{
		To:      reg.Email,
		Subject: "A seat opened up: " + ev.Title,
		Body: fmt.Sprintf(`Hi %s,

Good news: a seat opened up and it is now yours.

%s

Use the link from your earlier email to view or cancel your place.
`, reg.Name, eventLine(ev)),
	}
}

func (s *Service) eventCancelledEmail(ev model.Event, reg model.Registration) mailer.Message {
	return mailer.Message{
		To:      reg.Email,
		Subject: "Event cancelled: " + ev.Title,
		Body: fmt.Sprintf(`Hi %s,

The organizer has cancelled this event:

%s

Your registration has been removed.
`, reg.Name, eventLine(ev)),
	}
}
