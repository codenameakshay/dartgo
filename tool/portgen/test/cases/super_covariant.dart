abstract class Base {
  List<Object> get children => const [];
}

class Narrow extends Base {
  @override
  List<String> get children => const ['child'];
}

class Leaf extends Narrow {
  @override
  List<String> get children => [...super.children];
}
