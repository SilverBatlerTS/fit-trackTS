-- Test pgr_dijkstra functionality
SELECT pgr_dijkstra('SELECT id, source, target, cost FROM routing_edges_road_bike', 1, 5);
