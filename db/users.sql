CREATE TABLE `users` (
  `uuid` int NOT NULL AUTO_INCREMENT,
  `project` varchar(20) NOT NULL,
  `name` varchar(50) DEFAULT NULL,
  `id` varchar(50) NOT NULL,
  `hash` varchar(30) DEFAULT NULL,
  `type` varchar(20) NOT NULL,
  `credit` int NOT NULL,
  `activation` char(1) NOT NULL,
  PRIMARY KEY (`uuid`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci