import "a.dart";

mixin class M {
  static int x = 0;
}

class MixinApp = Base with M;
