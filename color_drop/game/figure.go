components {
  id: "figure"
  component: "/game/figure.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"square\"\nmaterial: \"/builtins/materials/sprite.material\"\ntextures { sampler: \"texture_sampler\" texture: \"/builtins/graphics/white.texturec\" }\n"
}
properties {
  id: "color"
  value: "red"
  type: PROPERTY_TYPE_HASH
}
properties {
  id: "fall_speed"
  value: "200"
  type: PROPERTY_TYPE_NUMBER
}
