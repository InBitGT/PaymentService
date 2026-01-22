package migration

import (
	"fmt"

	"PaymentService/db"
	"PaymentService/internal/modules/module_"
	"PaymentService/internal/modules/module_plan"
	"PaymentService/internal/modules/plan"
	"PaymentService/internal/modules/suscription"
)

func Migration() {
	database := db.Database()

	err := database.AutoMigrate(
		&plan.Plan{},
		&module_.Module{},
		&module_plan.ModulePlan{},
		&suscription.Suscription{},
	)

	if err != nil {
		panic(err)
	}

	fmt.Println("Migraciones de PaymentService ejecutadas")
}
