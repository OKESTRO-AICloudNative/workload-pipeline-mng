CREATE TABLE `projects` (
  `name` varchar(20) NOT NULL,
  `start_time` datetime(3) NOT NULL,
  `end_time` datetime(3) NOT NULL,
  `timeout` int NOT NULL,
  `activation` char(1) NOT NULL,
  `resources` text,
  PRIMARY KEY (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci