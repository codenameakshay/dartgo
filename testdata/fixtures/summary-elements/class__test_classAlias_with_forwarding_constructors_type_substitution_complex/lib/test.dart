class Base<T> {
  Base.ctor(T t, List<T> l);
}

class M {}

class MixinApp<U> = Base<List<U>> with M;
