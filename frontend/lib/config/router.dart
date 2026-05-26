import 'package:go_router/go_router.dart';
import 'package:frontend/screens/gallery_screen.dart';
import 'package:frontend/screens/generator_flow.dart';
import 'package:frontend/screens/editor_screen.dart';
import 'package:frontend/screens/login_screen.dart';
import 'package:shared_preferences/shared_preferences.dart';

final GoRouter appRouter = GoRouter(
  initialLocation: '/login',
  redirect: (context, state) async {
    final prefs = await SharedPreferences.getInstance();
    final isLoggedIn = prefs.getString('auth_token') != null;
    final isLoginRoute = state.matchedLocation == '/login';

    if (!isLoggedIn && !isLoginRoute) {
      return '/login';
    }
    if (isLoggedIn && isLoginRoute) {
      return '/';
    }
    return null;
  },
  routes: [
    GoRoute(path: '/', builder: (context, state) => const GalleryScreen()),
    GoRoute(path: '/login', builder: (context, state) => const LoginScreen()),
    GoRoute(
      path: '/generate',
      builder: (context, state) => const GeneratorFlowScreen(),
    ),
    GoRoute(
      path: '/editor/:paperId',
      builder: (context, state) {
        final paperId = state.pathParameters['paperId'] ?? 'unknown';
        return EditorScreen(paperId: paperId);
      },
    ),
  ],
);
