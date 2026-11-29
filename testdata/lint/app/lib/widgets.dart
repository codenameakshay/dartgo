import 'package:flutter/widgets.dart';
class Good extends StatefulWidget {
  Good({super.key});
  State createState() => State();
}
class Missing extends StatefulWidget {
  Missing();
  State createState() => State(1);
}
void f(Key key) {
  Container(child: Widget());
  Container(child: Widget(), height: 1);
  Container(child: Widget(), key: key);
  Container(key: key, child: Widget());
}
void use(BuildContext c) {}
void run(BuildContext c) async {
  await 1;
  use(c);
  if (c.mounted) use(c);
}
class LocalKey extends Key {}
class Base extends Widget {
  Base({LocalKey? key}) : super(key: key);
}
class Sub extends Base {
  Sub() : super();
}
