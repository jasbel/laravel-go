// Package perfumedashboard arma el panel principal de la sección de perfumería
// (Yanbal y otras marcas): acuerdos por responder, entregas personales en
// Cochabamba y ganancia real sobre costo.
package perfumedashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	pendingAgreementsCount, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		WhereEq("status", models.AgreementPending).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	pendingAgreements, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		WhereEq("status", models.AgreementPending).
		With("items").
		Oldest("created_at").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	activeAgreements, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		WhereIn("status", []models.AgreementStatus{models.AgreementApproved, models.AgreementCountered}).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	toDeliver, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		WhereNe("status", models.OrderCancelled).
		WhereNull("delivered_at").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	perfumeOrders, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		WhereNe("status", models.OrderCancelled).
		With("items").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	revenue := numeric.Decimal{}
	collected := numeric.Decimal{}
	costTotal := numeric.Decimal{}
	for _, order := range perfumeOrders {
		revenue = revenue.Add(order.Total)
		collected = collected.Add(order.PaidAmount)
		for _, item := range order.Items {
			if item.CostUnitPrice != nil {
				costTotal = costTotal.Add(item.CostUnitPrice.Mul(numeric.FromInt(item.Quantity)))
			}
		}
	}
	profit := models.Bolivianos(revenue.Sub(costTotal))

	recentOrders, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		Latest("created_at").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	settings, err := models.LoadPerfumeSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Perfumes/Dashboard", inertia.Props{
		"pendingAgreementsCount": pendingAgreementsCount,
		"activeAgreementsCount":  activeAgreements,
		"toDeliverCount":         toDeliver,
		"revenueTotal":           models.Bolivianos(revenue),
		"collectedTotal":         models.Bolivianos(collected),
		"costTotal":              models.Bolivianos(costTotal),
		"profitTotal":            profit,
		"pendingAgreements":      pendingAgreements,
		"recentOrders":           recentOrders,
		"settings":               settings,
	})
}
