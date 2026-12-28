class Product < ActiveRecord::Base
  validates :name, :location, presence: true, length: { maximum: 80 }
  validates :quantity, numericality: { only_integer: true, in: 0..99999 }
end
