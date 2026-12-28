Rails.application.routes.draw do
  root "products#index"
  resources :products, only: %i[new create show edit]
  post "products/:id/update", to: "products#update"
  post "products/:id/delete", to: "products#destroy"
end
