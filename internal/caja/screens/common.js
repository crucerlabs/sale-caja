// What most Mexican corner stores sell, to start a catalog in a minute. Generic names: the owner renames them.
const unit = (...names) => names.map((name) => ({ name, kind: "unit" }));
const weight = (...names) => names.map((name) => ({ name, kind: "weight" }));

export const commonProducts = [
  {
    group: "Bebidas",
    items: unit(
      "Refresco 600 ml",
      "Refresco 2 L",
      "Agua 600 ml",
      "Agua 1.5 L",
      "Jugo 1 L",
      "Cerveza 355 ml",
    ),
  },
  {
    group: "Pan y tortillas",
    items: [
      ...unit("Bolillo", "Telera", "Pan de caja", "Tortillas de harina"),
      ...weight("Tortillas de maíz"),
    ],
  },
  {
    group: "Lácteos y huevo",
    items: [
      ...unit(
        "Leche entera 1 L",
        "Leche deslactosada 1 L",
        "Crema 250 ml",
        "Yogurt bebible",
        "Mantequilla 90 g",
      ),
      ...weight("Huevo", "Queso fresco"),
    ],
  },
  {
    group: "Abarrotes",
    items: [
      ...weight("Arroz", "Frijol", "Azúcar"),
      ...unit(
        "Sal 1 kg",
        "Aceite 1 L",
        "Harina 1 kg",
        "Sopa de pasta",
        "Atún en lata",
        "Chiles en lata",
        "Café soluble",
        "Avena 400 g",
        "Galletas",
      ),
    ],
  },
  { group: "Salchichonería", items: weight("Jamón", "Salchicha", "Queso amarillo") },
  {
    group: "Frutas y verduras",
    items: weight("Jitomate", "Cebolla", "Papa", "Limón", "Plátano", "Aguacate", "Chile serrano"),
  },
  {
    group: "Botanas y dulces",
    items: unit(
      "Papas fritas",
      "Cacahuates",
      "Chicharrones",
      "Dulce suelto",
      "Chicle",
      "Paleta helada",
    ),
  },
  {
    group: "Limpieza e higiene",
    items: unit(
      "Jabón de barra",
      "Detergente 1 kg",
      "Cloro 1 L",
      "Papel higiénico 4 rollos",
      "Pasta de dientes",
      "Shampoo",
      "Servilletas",
    ),
  },
  { group: "Otros", items: unit("Hielo 5 kg", "Pilas AA", "Veladora") },
];
