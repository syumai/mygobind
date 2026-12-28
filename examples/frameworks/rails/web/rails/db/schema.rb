ActiveRecord::Schema[8.1].define(version: 1) do
  create_table :products do |t|
    t.string :name, null: false
    t.integer :quantity, null: false
    t.string :location, null: false
    t.timestamps
  end
  execute "INSERT INTO products (name,quantity,location,created_at,updated_at) VALUES
    ('Linen sketchbook',12,'Shelf A',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
    ('Graphite pencils',3,'Drawer 2',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
    ('Brass ruler',8,'Shelf B',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)"
end
