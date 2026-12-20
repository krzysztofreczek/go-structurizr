package view

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/krzysztofreczek/go-structurizr/pkg/model"
)

const (
	snippetUMLHead = `This diagram has been generated with go-structurizr 
[https://github.com/krzysztofreczek/go-structurizr]

@startuml
`
	snippetUMLTail = `
@enduml
`
	snippetUMLTitle = `
title {{title}}
`
	snippetSkinParamDefault = `
skinparam {
  shadowing false
  arrowFontSize 10
  defaultTextAlignment center
  wrapWidth 200
  maxMessageSize 100
}
hide stereotype
top to bottom direction

scale 4096 width
`
	snippetSkinParamGroup = `
skinparam rectangle<<_GROUP>> {
  FontColor #ffffff
  BorderColor #ffffff
}
`
	snippetSkinParamShape = `
skinparam {{shape}}<<{{shape_style}}>> {
  BackgroundColor {{background_color_hash}}
  FontColor {{font_color_hash}}
  BorderColor {{border_color_hash}}
}
`
	snippetComponent = `
rectangle {{group_name}} <<_GROUP>> {
	{{shape}} "=={{component_name}}\n<size:10>[{{component_kind}}{{component_technology}}]</size>\n\n{{component_desc}}" <<{{shape_style}}>> as {{component_id}}
}`
	snippetComponentConnection = `
{{component_id_from}} .[{{line_color_hash}}].> {{component_id_to}} : ""`

	paramComponentID          = "{{component_id}}"
	paramComponentIDFrom      = "{{component_id_from}}"
	paramComponentIDTo        = "{{component_id_to}}"
	paramComponentName        = "{{component_name}}"
	paramComponentKind        = "{{component_kind}}"
	paramComponentTechnology  = "{{component_technology}}"
	paramComponentDescription = "{{component_desc}}"
	paramTitle                = "{{title}}"
	paramGroupName            = "{{group_name}}"
	paramBackgroundColor      = "{{background_color_hash}}"
	paramFontColor            = "{{font_color_hash}}"
	paramBorderColor          = "{{border_color_hash}}"
	paramLineColor            = "{{line_color_hash}}"
	paramShape                = "{{shape}}"
	paramShapeStyle           = "{{shape_style}}"
)

func buildUMLHead() string {
	return snippetUMLHead
}

func buildUMLTail() string {
	return snippetUMLTail
}

func buildUMLTitle(
	title string,
) string {
	s := snippetUMLTitle
	s = strings.ReplaceAll(s, paramTitle, title)
	return s
}

func buildSkinParamDefault() string {
	return snippetSkinParamDefault
}

func buildSkinParamGroup() string {
	return snippetSkinParamGroup
}

func buildSkinParamShape(
	name string,
	backgroundColor color.Color,
	fontColor color.Color,
	borderColor color.Color,
	shape string,
) string {
	s := snippetSkinParamShape
	s = strings.ReplaceAll(s, paramShapeStyle, name)
	s = strings.ReplaceAll(s, paramBackgroundColor, toHex(backgroundColor))
	s = strings.ReplaceAll(s, paramFontColor, toHex(fontColor))
	s = strings.ReplaceAll(s, paramBorderColor, toHex(borderColor))
	s = strings.ReplaceAll(s, paramShape, shape)
	return s
}

func buildComponent(
	c model.Component,
	shape string,
	shapeStyle string,
	group string,
) string {
	s := snippetComponent
	s = strings.ReplaceAll(s, paramShape, shape)
	s = strings.ReplaceAll(s, paramShapeStyle, shapeStyle)
	s = strings.ReplaceAll(s, paramComponentID, c.ID)
	s = strings.ReplaceAll(s, paramComponentName, c.Name)
	s = strings.ReplaceAll(s, paramComponentKind, c.Kind)
	s = strings.ReplaceAll(s, paramComponentDescription, c.Description)
	s = strings.ReplaceAll(s, paramGroupName, group)

	technology := c.Technology
	if technology != "" {
		technology = ":" + technology
	}
	s = strings.ReplaceAll(s, paramComponentTechnology, technology)

	return s
}

func buildComponentConnection(
	fromID string,
	toID string,
	lineColor color.Color,
) string {
	s := snippetComponentConnection
	s = strings.ReplaceAll(s, paramComponentIDFrom, fromID)
	s = strings.ReplaceAll(s, paramComponentIDTo, toID)
	s = strings.ReplaceAll(s, paramLineColor, toHex(lineColor))
	return s
}

func toHex(c color.Color) string {
	rgba := color.RGBAModel.Convert(c).(color.RGBA)
	return fmt.Sprintf("#%.2x%.2x%.2x", rgba.R, rgba.G, rgba.B)
}
