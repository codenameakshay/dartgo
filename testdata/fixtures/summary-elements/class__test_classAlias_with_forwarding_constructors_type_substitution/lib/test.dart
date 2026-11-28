class Base<T> {
  Base.ctor(T t, List<T> l);
}

class M {}

class MixinApp = Base with M;
