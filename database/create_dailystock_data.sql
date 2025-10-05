CREATE TABLE daily_stock_data (
    id INT AUTO_INCREMENT PRIMARY KEY,
    symbol VARCHAR(20),
    date DATE,
    open FLOAT,
    high FLOAT,
    low FLOAT,
    close FLOAT,
    volume FLOAT
);
ALTER TABLE daily_stock_data ADD UNIQUE KEY unique_symbol_date (symbol, date);
