components {
  id: "spawner"
  component: "/game/spawner.script"
}
components {
  id: "figure_factory"
  component: "/game/figure.go"
}
embedded_components {
  id: "figure_factory"
  type: "factory"
  data: "prototype: \"/game/figure.go\"\n"
}
