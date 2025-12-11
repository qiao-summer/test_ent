# Schema Edge Patterns

- **Edge Schema (M2M through Junction Table)**:
  - Junction Entity (`RoleMenu`) *must* explicit fields for foreign keys (`role_id`, `menu_id`).
  - Junction Entity *must* have `edge.To` relationships to both sides with `.Field("fk_id")`.
  - Main Entities (`Role`, `Menu`) use `.Through("junction_table", JunctionEntity.Type)`.
  - Indexes on the junction table are crucial for data integrity (e.g., `(role_id, menu_id)`).
