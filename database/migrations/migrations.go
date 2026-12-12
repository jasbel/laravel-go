package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_120543_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_06_120546_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_06_120549_create_products_table", Run: createProductsTable},
	{Name: "2026_12_06_120551_create_orders_table", Run: createOrdersTable},
	{Name: "2026_12_06_120554_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_07_010000_add_status_to_products_table", Run: addStatusToProductsTable},
	{Name: "2026_12_07_010001_create_product_presets_table", Run: createProductPresetsTable},
	{Name: "2026_12_07_010002_create_product_suggestions_table", Run: createProductSuggestionsTable},
	{Name: "2026_12_09_000000_add_customer_fields_to_users_table", Run: addCustomerFieldsToUsersTable},
	{Name: "2026_12_09_000001_create_access_tokens_table", Run: createAccessTokensTable},
	{Name: "2026_12_09_000002_add_user_to_orders_table", Run: addUserToOrdersTable},
	{Name: "2026_12_11_120000_add_wholesale_pricing", Run: addWholesalePricing},
	{Name: "2026_12_11_140000_create_payment_methods_table", Run: createPaymentMethodsTable},
	{Name: "2026_12_11_160000_add_delivery_to_orders_table", Run: addDeliveryToOrdersTable},
	{Name: "2026_12_12_100000_reprice_suggested_prices", Run: repriceSuggestedPrices},
	{Name: "2026_12_12_110000_merge_anero_into_size_zero", Run: mergeAneroIntoSizeZero},
	{Name: "2026_12_12_140000_add_delivery_note_to_orders_table", Run: addDeliveryNoteToOrdersTable},
	{Name: "2026_12_12_140001_add_on_order_to_products_table", Run: addOnOrderToProductsTable},
	{Name: "2026_12_12_150000_create_delivery_options_table", Run: createDeliveryOptionsTable},
}
