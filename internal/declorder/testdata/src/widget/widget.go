package widget

type (
	Widget struct{}

	Part struct{}
)

func New() Widget { return Widget{} }

func NewInRed() Widget { return Widget{} }

func NewWidget() *Widget { return nil } // want `constructor NewWidget of Widget should be named New: the type has the package's name`

func NewWidgetInBlue() (Widget, error) { return Widget{}, nil } // want `constructor NewWidgetInBlue of Widget should be named NewInBlue: the type has the package's name`

func NewPart() Part { return Part{} }
