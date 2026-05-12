package renderer

import "context"

type Renderer interface {
	Run(context.Context) error
}
