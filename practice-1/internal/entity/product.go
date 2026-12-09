package entity

type Product struct {
	id    string
	title string
}

func NewProduct(id, title string) *Product {
	return &Product{
		id:    id,
		title: title,
	}
}

func (p *Product) ID() string {
	return p.id
}

func (p *Product) Title() string {
	return p.title
}

func (p *Product) SetID(id string) {
	p.id = id
}

func (p *Product) SetTitle(title string) {
	p.title = title
}
