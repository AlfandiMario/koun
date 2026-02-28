-- Default wallets
INSERT INTO wallet ("WalletName", "WalletColor", "WalletIcon", "WalletInitialBalance", "WalletOrder") VALUES
    ('Cash',      '#22c55e', '💵', 0, 1),
    ('Dana',      '#3b82f6', '💳', 0, 2),
    ('BNI',       '#f97316', '🏦', 0, 3),
    ('Jago',      '#eab308', '🐝', 0, 4),
    ('BRI',       '#0ea5e9', '🏦', 0, 5),
    ('ShopeePay', '#ef4444', '🛒', 0, 6);

-- Default categories (income)
INSERT INTO category ("CategoryName", "CategoryType", "CategoryIcon", "CategoryOrder") VALUES
    ('Salary',        'income',  '💼', 1),
    ('Reimbursement', 'income',  '🔄', 2),
    ('Gift/People',   'income',  '🎁', 3),
    ('Adjustment',    'income',  '⚖️', 4),
    ('Other Income',  'income',  '💵', 5);

-- Default categories (expense)
INSERT INTO category ("CategoryName", "CategoryType", "CategoryIcon", "CategoryOrder") VALUES
    ('Foods',                  'expense', '🍕', 1),
    ('Basic Needs',            'expense', '🛍️', 2),
    ('Bills',                  'expense', '📄', 3),
    ('Transport',              'expense', '🚗', 4),
    ('Health',                 'expense', '💊', 5),
    ('Pet',                    'expense', '🐱', 6),
    ('Sharing/Infaq/Zakat',    'expense', '🤲', 7),
    ('Parkir',                 'expense', '🅿️', 8),
    ('Home/Utilities',         'expense', '🏠', 9),
    ('Admin',                  'expense', '🏧', 10),
    ('Shopping',               'expense', '🛒', 11),
    ('Entertainment',          'expense', '🎮', 12),
    ('Education',              'expense', '📚', 13),
    ('Adjustment',             'expense', '⚖️', 14),
    ('Other',                  'expense', '📦', 15);

-- Default assets
INSERT INTO asset ("AssetName", "AssetIcon", "AssetValue", "AssetOrder") VALUES
    ('StockBit',  '📈', 0, 1),
    ('Bibit',     '🌱', 0, 2),
    ('Emas',      '🥇', 0, 3),
    ('Mangantri', '🏦', 0, 4);
