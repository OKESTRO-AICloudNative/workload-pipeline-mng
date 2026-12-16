CREATE TABLE `execution` (
  `no` int NOT NULL AUTO_INCREMENT,
  `t_no` int NOT NULL,
  `start_time` datetime(3) DEFAULT NULL,
  `end_time` datetime(3) DEFAULT NULL,
  `node_name` varchar(30) DEFAULT NULL,
  `running_time` float DEFAULT NULL,
  `code` varchar(25) DEFAULT NULL,
  `log_path` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`no`,`t_no`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci