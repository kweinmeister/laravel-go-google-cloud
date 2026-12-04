package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Ticket = factory.New(func(fake *factory.Faker) models.Ticket {
	return models.Ticket{
		Subject: fake.Sentence(),
		Body:    fake.Paragraph(),
	}
}).For("user", User)
