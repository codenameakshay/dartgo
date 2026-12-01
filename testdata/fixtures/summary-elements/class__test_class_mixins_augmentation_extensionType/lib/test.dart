mixin A {}

extension type B(int it) {}

mixin C {}

class D extends Object with A, B {}

augment class D with C {}
