class ProductsController < ActionController::Base
  # The private Rack handler accepts JSON updates from the bundled UI.
  protect_from_forgery with: :null_session
  before_action :load_product, only: %i[show edit update destroy]
  before_action :require_json, only: %i[create update destroy]
  after_action { response.headers["Cache-Control"] = "no-store" }
  rescue_from ActiveRecord::RecordNotFound do
    render plain: "Item not found", status: :not_found
  end

  def index
    @low = params[:filter] == "low"
    @items = @low ? Product.where("quantity < 5") : Product.all
    @items = @items.order(:name)
    @title = "Inventory"
    render :screen
  end

  def show
    @title = @product.name
    render :screen
  end

  def new
    @product = Product.new(quantity: 1)
    edit
  end

  def edit
    @editing = true
    @title = @product.persisted? ? "Edit item" : "New item"
    render :screen
  end

  def create
    @product = Product.new
    update
  end

  def update
    if @product.update(params.permit(:name, :location, :quantity))
      render json: { path: "/products/#{@product.id}" }
    else
      render json: { error: @product.errors.full_messages.first }, status: :unprocessable_content
    end
  end

  def destroy
    @product.destroy!
    render json: { path: "/" }
  end

  private

  def load_product
    @product = Product.find(params[:id])
  end

  def require_json
    head :unsupported_media_type unless request.media_type == "application/json"
  end
end
