CREATE TABLE `access_history` (
  `no` int NOT NULL AUTO_INCREMENT,
  `project` varchar(20) DEFAULT NULL,
  `id` varchar(50) DEFAULT NULL,
  `ip_address` varchar(30) DEFAULT NULL,
  `time_stamp` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`no`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci