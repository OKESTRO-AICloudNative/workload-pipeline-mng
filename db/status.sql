CREATE TABLE `status` (
  `t_no` int NOT NULL AUTO_INCREMENT,
  `project` varchar(20) NOT NULL,
  `id` varchar(50) NOT NULL,
  `name` varchar(50) DEFAULT NULL,
  `status` varchar(30) DEFAULT NULL,
  `auto_execute` char(1) NOT NULL,
  `is_done` char(1) DEFAULT NULL,
  PRIMARY KEY (`t_no`)
) ENGINE=InnoDB AUTO_INCREMENT=1000 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci