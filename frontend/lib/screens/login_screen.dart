import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:dio/dio.dart';
import 'package:frontend/services/api_client.dart';

class LoginScreen extends ConsumerStatefulWidget {
  const LoginScreen({super.key});

  @override
  ConsumerState<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends ConsumerState<LoginScreen> {
  static const _testEmail = 'teacher@test.com';
  static const _testPassword = 'Test@12345';

  final _formKey = GlobalKey<FormState>();
  final _nameController = TextEditingController();
  final _emailController = TextEditingController();
  final _passwordController = TextEditingController();
  bool _isLogin = true;
  bool _isLoading = false;
  String? _authMessage;
  bool _isAuthError = false;

  @override
  void dispose() {
    _nameController.dispose();
    _emailController.dispose();
    _passwordController.dispose();
    super.dispose();
  }

  void _submit() async {
    if (!_formKey.currentState!.validate()) return;
    ScaffoldMessenger.of(context).clearSnackBars();
    setState(() {
      _isLoading = true;
      _authMessage = null;
      _isAuthError = false;
    });
    try {
      final api = ref.read(apiClientProvider);
      final payload = {
        "email": _emailController.text.trim(),
        "password": _passwordController.text,
      };
      if (_isLogin) {
        final res = await api.post('auth/login', data: payload);
        final token = res.data['token'];
        if (token != null) {
          await api.saveSession(token, res.data['user']?['role'] ?? 'teacher');
          if (mounted) context.go('/');
        }
      } else {
        await api.post(
          'auth/register',
          data: {"name": _nameController.text.trim(), ...payload},
        );
        if (mounted) {
          _passwordController.clear();
          setState(() {
            _isLogin = true;
            _isAuthError = false;
            _authMessage = "Account created. Please sign in to continue.";
          });
        }
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _isAuthError = true;
          _authMessage = _friendlyAuthError(e);
        });
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  String _friendlyAuthError(Object error) {
    if (error is DioException) {
      final statusCode = error.response?.statusCode;
      final data = error.response?.data;
      final serverMessage = data is Map ? data['error']?.toString() : null;

      if (statusCode == 401) {
        return "We couldn't sign you in. Check your email and password, or use the test account shown on this screen.";
      }
      if (statusCode == 409) {
        return "An account with this email already exists. Please sign in instead.";
      }
      if (statusCode == 429) {
        return serverMessage ??
            "Too many attempts. Please wait a minute and try again.";
      }
      if (statusCode == 400 && serverMessage != null) {
        return serverMessage;
      }
      if (error.type == DioExceptionType.connectionError ||
          error.type == DioExceptionType.connectionTimeout) {
        return "Unable to reach the backend. Please make sure the server is running on localhost:8080.";
      }
    }
    return "Something went wrong. Please try again.";
  }

  void _fillTestAccount() {
    setState(() {
      _isLogin = true;
      _emailController.text = _testEmail;
      _passwordController.text = _testPassword;
      _authMessage = null;
      _isAuthError = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: LayoutBuilder(
        builder: (context, constraints) {
          final isWide = constraints.maxWidth >= 900;
          final form = _buildAuthForm(context);
          if (!isWide) {
            return Center(
              child: SingleChildScrollView(
                padding: const EdgeInsets.all(24),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 460),
                  child: form,
                ),
              ),
            );
          }
          return Row(
            children: [
              Expanded(flex: 5, child: _buildBrandPanel(context)),
              Expanded(
                flex: 4,
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 460),
                    child: form,
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }

  Widget _buildBrandPanel(BuildContext context) {
    return Container(
      color: Theme.of(context).colorScheme.primaryContainer,
      padding: const EdgeInsets.all(48),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 520),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Icon(
                Icons.school_outlined,
                size: 72,
                color: Theme.of(context).colorScheme.onPrimaryContainer,
              ),
              const SizedBox(height: 32),
              Text(
                "OBE Question Paper Studio",
                style: Theme.of(context).textTheme.displaySmall?.copyWith(
                  fontWeight: FontWeight.w800,
                  color: Theme.of(context).colorScheme.onPrimaryContainer,
                ),
              ),
              const SizedBox(height: 16),
              Text(
                "Generate, review, secure, and export assessment papers from a controlled question bank.",
                style: Theme.of(context).textTheme.titleMedium?.copyWith(
                  color: Theme.of(
                    context,
                  ).colorScheme.onPrimaryContainer.withValues(alpha: .78),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildAuthForm(BuildContext context) {
    return Form(
      key: _formKey,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            _isLogin ? "Sign in" : "Create account",
            style: Theme.of(
              context,
            ).textTheme.headlineMedium?.copyWith(fontWeight: FontWeight.w800),
          ),
          const SizedBox(height: 8),
          Text(
            _isLogin
                ? "Use your assigned account to continue."
                : "Create a teacher account with a secure password.",
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
          if (_isLogin) ...[
            const SizedBox(height: 16),
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: Theme.of(context).colorScheme.surfaceContainerHighest,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(
                  color: Theme.of(context).colorScheme.outlineVariant,
                ),
              ),
              child: Row(
                children: [
                  Icon(
                    Icons.verified_user_outlined,
                    color: Theme.of(context).colorScheme.primary,
                  ),
                  const SizedBox(width: 12),
                  const Expanded(
                    child: Text("Test account: teacher@test.com / Test@12345"),
                  ),
                  TextButton(
                    onPressed: _fillTestAccount,
                    child: const Text("Use"),
                  ),
                ],
              ),
            ),
          ],
          const SizedBox(height: 32),
          if (_authMessage != null) ...[
            _AuthMessagePanel(message: _authMessage!, isError: _isAuthError),
            const SizedBox(height: 16),
          ],
          if (!_isLogin) ...[
            TextFormField(
              controller: _nameController,
              textInputAction: TextInputAction.next,
              validator: (value) => (value == null || value.trim().isEmpty)
                  ? "Name is required"
                  : null,
              decoration: const InputDecoration(
                labelText: "Full name",
                prefixIcon: Icon(Icons.person_outline),
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 16),
          ],
          TextFormField(
            controller: _emailController,
            keyboardType: TextInputType.emailAddress,
            textInputAction: TextInputAction.next,
            validator: (value) {
              final email = value?.trim() ?? "";
              return email.contains('@') ? null : "Enter a valid email";
            },
            decoration: const InputDecoration(
              labelText: "Email address",
              prefixIcon: Icon(Icons.email_outlined),
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          TextFormField(
            controller: _passwordController,
            obscureText: true,
            onFieldSubmitted: (_) => _isLoading ? null : _submit(),
            validator: (value) => (value == null || value.length < 8)
                ? "Password must be at least 8 characters"
                : null,
            decoration: const InputDecoration(
              labelText: "Password",
              prefixIcon: Icon(Icons.lock_outline),
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 28),
          SizedBox(
            height: 52,
            child: FilledButton.icon(
              onPressed: _isLoading ? null : _submit,
              icon: _isLoading
                  ? const SizedBox(
                      width: 18,
                      height: 18,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : Icon(_isLogin ? Icons.login : Icons.person_add_alt),
              label: Text(_isLogin ? "Sign in" : "Register"),
            ),
          ),
          const SizedBox(height: 16),
          TextButton(
            onPressed: _isLoading
                ? null
                : () => setState(() {
                    _isLogin = !_isLogin;
                    _authMessage = null;
                    _isAuthError = false;
                  }),
            child: Text(
              _isLogin ? "Create a new account" : "Use an existing account",
            ),
          ),
        ],
      ),
    );
  }
}

class _AuthMessagePanel extends StatelessWidget {
  const _AuthMessagePanel({required this.message, required this.isError});

  final String message;
  final bool isError;

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final foreground = isError ? colorScheme.error : colorScheme.primary;
    final background = isError
        ? colorScheme.errorContainer.withValues(alpha: .45)
        : colorScheme.primaryContainer.withValues(alpha: .45);

    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: foreground.withValues(alpha: .35)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            isError ? Icons.info_outline : Icons.check_circle_outline,
            color: foreground,
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              message,
              style: Theme.of(
                context,
              ).textTheme.bodyMedium?.copyWith(color: foreground),
            ),
          ),
        ],
      ),
    );
  }
}
