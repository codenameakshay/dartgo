class Key {}
class Widget { const Widget({Key? key}); }
abstract class StatefulWidget extends Widget {
  const StatefulWidget({super.key});
  State createState();
}
abstract class BuildContext { bool get mounted; }
class State { State([int value = 0]); }
