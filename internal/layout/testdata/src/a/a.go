package a

type (
	Exported struct{}

	unexported struct{} // want `unexported type unexported should be declared before exported type Exported`

	Repository struct{}
)

func NewRepository() *Repository { return nil }

func NewExported() Exported { return Exported{} }

func NewFromNothing() Exported { return Exported{} } // want `constructor NewFromNothing of Exported should be named NewExportedFromNothing`

func newUnexported() unexported { return unexported{} }

func (Exported) Public() {}

func (Exported) private() {}

func (Exported) Late() {} // want `exported method Late should be declared before unexported method private`

func NewTooLate() *Repository { return nil } // want `constructor NewTooLate should be declared before unexported method private` `constructor NewTooLate of Repository should be named NewRepositoryTooLate`

func Helper() {}

func NewString() string { return "" }

func helper() {}

func Again() {} // want `exported function Again should be declared before unexported function helper`

func (unexported) Method() {} // want `exported method Method should be declared before unexported function helper`

func Newspaper() Exported { return Exported{} } // want `exported function Newspaper should be declared before unexported function helper`
