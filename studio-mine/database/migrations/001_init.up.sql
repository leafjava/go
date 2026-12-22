CREATE TABLE IF NOT EXISTS sq_menu (
    id BIGINT NOT NULL AUTO_INCREMENT,
    name VARCHAR(64) NOT NULL,
    url VARCHAR(255) NOT NULL DEFAULT '',
    sort INT NOT NULL DEFAULT 0,
    status TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS sq_post (
    id BIGINT NOT NULL AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    body MEDIUMTEXT NOT NULL,
    hot_num INT NOT NULL DEFAULT 0,
    status TINYINT NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS sq_setting (
    id BIGINT NOT NULL AUTO_INCREMENT,
    var_name VARCHAR(64) NOT NULL,
    value TEXT NOT NULL,
    status VARCHAR(8) NOT NULL DEFAULT 'yes',
    PRIMARY KEY (id),
    UNIQUE KEY uk_var (var_name)
);

CREATE TABLE IF NOT EXISTS sq_managers (
    id BIGINT NOT NULL AUTO_INCREMENT,
    username VARCHAR(64) NOT NULL,
    password VARCHAR(255) NOT NULL,
    role_id BIGINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    UNIQUE KEY uk_username(username)
);

INSERT INTO sq_menu (name, url, sort, status) VALUES ('首页','/',1,1);

INSERT INTO sq_post (title,body,hot_num,status) VALUES ('第一篇', '<p>从菜单接口走到页面。</p>', 0, 1);

INSERT INTO sq_setting (var_name,value,status) VALUES ('site_name','Studio','yes');
