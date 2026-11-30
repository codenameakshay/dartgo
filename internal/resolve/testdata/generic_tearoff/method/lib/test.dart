class F<S, T> { T convert(S value) => throw UnimplementedError(); void accept(Iterable<T> values) {} void f(Iterable<S> values) => accept(values.map(convert).toList()); }
