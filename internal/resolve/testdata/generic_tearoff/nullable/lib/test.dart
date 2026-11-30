class C<D, S extends Object> { S? convert(D value) => null; void accept(Iterable<S> values) {} void f(Iterable<D> values) { final mapped = values.map(convert); accept(mapped.nonNulls); } }
