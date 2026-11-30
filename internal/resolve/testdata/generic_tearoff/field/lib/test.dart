class M<S, T> { final T Function(S) mapper; M(this.mapper); List<T> map(List<S> values) => values.map(mapper).toList(); }
