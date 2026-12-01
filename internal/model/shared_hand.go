package model

func (this *typeImplObj) DisplayStringShared() string {
	return this.self.GetDisplayString(false, false, true)
}
