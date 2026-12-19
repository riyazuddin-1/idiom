package config

import (
	"context"
	"idiom-api-services/domains/identities"
	"idiom-api-services/domains/organizations"
	"idiom-api-services/domains/projects"
	"idiom-api-services/domains/sessions"
	"idiom-api-services/packages/database/postgres"
	"idiom-api-services/packages/email"
	"idiom-api-services/packages/jwt"
	"log"
)

var (
	PG            *postgres.Postgres
	Identities    *identities.Service
	Sessions      *sessions.Service
	Organizations *organizations.Service
	Members       *organizations.MemberService
	Projects      *projects.Service
	EmailSender   email.Sender
	JWTSettings   *jwt.JWTSettings
)

func Initialize(ctx context.Context) error {
	pg, err := postgres.Init(ctx, PostgresDSN)
	if err != nil {
		log.Fatalf("failed to initialize postgres: %v", err)
		return err
	}

	PG = pg
	Identities = identities.NewService(PG)
	Sessions = sessions.NewService(PG)
	Organizations = organizations.NewService(PG)
	Members = organizations.NewMemberService(PG)
	Projects = projects.NewService(PG)
	EmailSender = email.NewHTTPMailSender()

	JWTSettings = jwt.NewJWTSettings(
		"",
		JWTPublicKey,
		0,
		TokenIssuer,
	)

	return nil
}

func Close() {
	if PG != nil {
		PG.Close()
	}
}
