CREATE TABLE IF NOT EXISTS `yweet` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `user_id` bigint NOT NULL,
    `content` TEXT NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    /* TODO: image_attachmentsを外部キーとして追加する
        →テーブルを追加するべき
     */
    PRIMARY KEY (`id`),
    FOREIGN KEY (`user_id`) REFERENCES `user`(`id`) ON DELETE CASCADE
);
