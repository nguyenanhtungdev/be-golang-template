CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS products CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS accounts CASCADE;
DROP TABLE IF EXISTS roles CASCADE;

CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    permissions TEXT[],
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    is_active BOOLEAN DEFAULT true,
    is_verified BOOLEAN DEFAULT false,
    last_login_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    role_name TEXT NOT NULL
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id UUID UNIQUE REFERENCES accounts(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL UNIQUE,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    full_name VARCHAR(200) GENERATED ALWAYS AS (last_name || ' ' || first_name) STORED,
    phone VARCHAR(20),
    date_of_birth TEXT,
    gender VARCHAR(10) CHECK (gender IN ('male', 'female', 'other')),
    address TEXT,
    city VARCHAR(100),
    country VARCHAR(100),
    postal_code VARCHAR(20),
    avatar_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    description TEXT,
    price DECIMAL(10,2) NOT NULL CHECK (price >= 0),
    cost_price DECIMAL(10,2) CHECK (cost_price >= 0),
    sku VARCHAR(100) UNIQUE,
    category VARCHAR(100),
    brand VARCHAR(100),
    stock_quantity INTEGER DEFAULT 0 CHECK (stock_quantity >= 0),
    min_stock_level INTEGER DEFAULT 0,
    weight DECIMAL(8,3),
    dimensions JSONB,
    image TEXT,
    images TEXT[],
    tags TEXT[],
    is_active BOOLEAN DEFAULT true,
    is_featured BOOLEAN DEFAULT false,
    created_by UUID REFERENCES accounts(id),
    updated_by UUID REFERENCES accounts(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL UNIQUE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'processing', 'shipped', 'delivered', 'cancelled', 'refunded')),
    total_amount DECIMAL(10,2) NOT NULL CHECK (total_amount >= 0),
    tax_amount DECIMAL(10,2) DEFAULT 0 CHECK (tax_amount >= 0),
    shipping_amount DECIMAL(10,2) DEFAULT 0 CHECK (shipping_amount >= 0),
    discount_amount DECIMAL(10,2) DEFAULT 0 CHECK (discount_amount >= 0),
    payment_method VARCHAR(50),
    payment_status VARCHAR(20) DEFAULT 'pending' CHECK (payment_status IN ('pending', 'paid', 'failed', 'refunded')),
    shipping_address JSONB,
    billing_address JSONB,
    notes TEXT,
    shipped_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price DECIMAL(10,2) NOT NULL CHECK (unit_price >= 0),
    total_price DECIMAL(10,2) NOT NULL CHECK (total_price >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_accounts_username ON accounts(username);
CREATE INDEX idx_accounts_role_id ON accounts(role_id);
CREATE INDEX idx_users_account_id ON users(account_id);
CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_products_category ON products(category);
CREATE INDEX idx_products_is_active ON products(is_active);
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_code ON orders(code);
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);

INSERT INTO roles (id, name, description, permissions) VALUES
(uuid_generate_v4(), 'admin', 'Administrator with management access', ARRAY['users:read', 'users:write', 'products:read', 'products:write', 'orders:read', 'orders:write']),
(uuid_generate_v4(), 'user', 'Regular user', ARRAY['orders:read', 'profile:read', 'profile:write']),
(uuid_generate_v4(), 'customer', 'Regular customer', ARRAY['orders:read', 'profile:read', 'profile:write']);

INSERT INTO accounts (id, username,  password, role_id, role_name) VALUES
(uuid_generate_v4(), 'admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', (SELECT id FROM roles WHERE name = 'admin'), 'admin'),
(uuid_generate_v4(), 'customer1', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', (SELECT id FROM roles WHERE name = 'customer'), 'customer');

INSERT INTO users (id, account_id, email, first_name, last_name, phone, address, city, country) VALUES
(uuid_generate_v4(), (SELECT id FROM accounts WHERE username = 'admin'), 'admin@example.com', 'Admin', 'User', '+84901234567', '123 Admin St', 'Ho Chi Minh City', 'Vietnam'),
(uuid_generate_v4(), (SELECT id FROM accounts WHERE username = 'customer1'), 'customer1@example.com', 'Nguyen', 'Van A', '+84912345678', '456 Customer Ave', 'Hanoi', 'Vietnam');

INSERT INTO products (id, name, display_name, description, price, cost_price, sku, category, brand, stock_quantity, image, created_by, updated_by) VALUES
(uuid_generate_v4(), 'Serum Vitamin C Klairs', 'Klairs Freshly Juiced Vitamin Drop', 'Serum dưỡng sáng da với vitamin C tự nhiên', 650000.00, 480000.00, 'KLR-VITC-001', 'Skincare', 'Klairs', 100, 'https://images.example.com/klairs-vitamin-c.jpg', (SELECT id FROM accounts WHERE username = 'admin'), (SELECT id FROM accounts WHERE username = 'admin')),
(uuid_generate_v4(), 'Kem Chống Nắng Innisfree', 'Innisfree Daily UV Protection Cream', 'Kem chống nắng SPF50+ PA+++, không gây nhờn', 450000.00, 320000.00, 'INF-SUN-001', 'Skincare', 'Innisfree', 80, 'https://images.example.com/innisfree-sunscreen.jpg', (SELECT id FROM accounts WHERE username = 'admin'), (SELECT id FROM accounts WHERE username = 'admin')),
(uuid_generate_v4(), 'Son Kem Lì 3CE', '3CE Velvet Lip Tint', 'Son kem lì bền màu, không khô môi', 580000.00, 420000.00, '3CE-LIP-001', 'Makeup', '3CE', 60, 'https://images.example.com/3ce-lip-tint.jpg', (SELECT id FROM accounts WHERE username = 'admin'), (SELECT id FROM accounts WHERE username = 'admin')),
(uuid_generate_v4(), 'Toner Hoa Hồng Some By Mi', 'Some By Mi Rose Intensive Tone-up Cream', 'Toner cân bằng pH với chiết xuất hoa hồng', 380000.00, 280000.00, 'SBM-ROSE-001', 'Skincare', 'Some By Mi', 90, 'https://images.example.com/somebymi-rose-toner.jpg', (SELECT id FROM accounts WHERE username = 'admin'), (SELECT id FROM accounts WHERE username = 'admin')),
(uuid_generate_v4(), 'Cushion BB Cream Laneige', 'Laneige Neo Cushion Matte', 'Cushion che khuyết điểm, tự nhiên và lâu trôi', 850000.00, 650000.00, 'LNG-CUSH-001', 'Makeup', 'Laneige', 45, 'https://images.example.com/laneige-cushion.jpg', (SELECT id FROM accounts WHERE username = 'admin'), (SELECT id FROM accounts WHERE username = 'admin')),
(uuid_generate_v4(), 'Mặt Nạ Giấy The Face Shop', 'The Face Shop Real Nature Mask Sheet', 'Mặt nạ giấy cấp ẩm với chiết xuất thực vật', 25000.00, 18000.00, 'TFS-MASK-001', 'Skincare', 'The Face Shop', 200, 'https://images.example.com/faceshop-mask.jpg', (SELECT id FROM accounts WHERE username = 'admin'), (SELECT id FROM accounts WHERE username = 'admin'));

INSERT INTO orders (id, code, user_id, total_amount, shipping_address) VALUES
(uuid_generate_v4(), '230813', (SELECT id FROM users WHERE account_id = (SELECT id FROM accounts WHERE username = 'customer1')), 1030000.00, '{"address": "456 Customer Ave", "city": "Hanoi", "country": "Vietnam", "postal_code": "100000"}'::jsonb);

INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, total_price) VALUES
(uuid_generate_v4(), (SELECT id FROM orders WHERE code = '230813'), (SELECT id FROM products WHERE sku = 'KLR-VITC-001'), 1, 650000.00, 650000.00),
(uuid_generate_v4(), (SELECT id FROM orders WHERE code = '230813'), (SELECT id FROM products WHERE sku = 'SBM-ROSE-001'), 1, 380000.00, 380000.00);

CREATE OR REPLACE FUNCTION check_account_role_name()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.role_name NOT IN ('admin', 'user', 'customer') THEN
        RAISE EXCEPTION 'Invalid role_name: %, only admin, user, customer allowed', NEW.role_name;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_check_account_role_name ON accounts;

CREATE TRIGGER trg_check_account_role_name
BEFORE INSERT ON accounts
FOR EACH ROW
EXECUTE FUNCTION check_account_role_name();
