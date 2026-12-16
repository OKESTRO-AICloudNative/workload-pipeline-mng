CREATE TABLE `submission` (
  `no` int NOT NULL AUTO_INCREMENT,
  `t_no` int NOT NULL,
  `start_time` datetime(3) DEFAULT NULL,
  `end_time` datetime(3) DEFAULT NULL,
  `server` varchar(5) DEFAULT NULL,
  `path` varchar(255) DEFAULT NULL,
  `file_name` varchar(60) DEFAULT NULL,
  `size` int DEFAULT NULL,
  `hash` text,
  `rate` float DEFAULT NULL,
  `speed` float DEFAULT NULL,
  `log_path` varchar(255) DEFAULT NULL,
  `args` json DEFAULT NULL,
  PRIMARY KEY (`no`,`t_no`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci