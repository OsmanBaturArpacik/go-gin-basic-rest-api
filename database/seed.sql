-- 1. Tabloyu oluştur
CREATE TABLE IF NOT EXISTS processes (
                                         id           INTEGER PRIMARY KEY AUTOINCREMENT,
                                         process_name TEXT,
                                         is_alive     BOOLEAN,
                                         pid          INTEGER
);

-- 2. Tabloyu temizle (varsa)
DELETE FROM processes;

-- 3. 500 tane rastgele veri ekle
WITH RECURSIVE cnt(n) AS (
    SELECT 1
    UNION ALL
    SELECT n + 1 FROM cnt WHERE n < 500
)
INSERT INTO processes (process_name, is_alive, pid)
SELECT
    (CASE (ABS(RANDOM()) % 5)
         WHEN 0 THEN 'chrome.exe'
         WHEN 1 THEN 'msedge.exe'
         WHEN 2 THEN 'explorer.exe'
         WHEN 3 THEN 'notepad.exe'
         WHEN 4 THEN 'svchost.exe'
        END),
    (ABS(RANDOM()) % 2), -- 0 veya 1 (false/true)
    (ABS(RANDOM()) % 9000 + 1000) -- 1000 ile 9999 arası PID
FROM cnt;

-- windows create .db file: Get-Content seed.sql | sqlite3 processes.db