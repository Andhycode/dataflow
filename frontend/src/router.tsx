import { createBrowserRouter } from 'react-router-dom';
import {
  HomeRedirect,
  ProtectedRoute,
  PublicOnlyRoute,
  RoleRoute,
} from './components/routing/RouteGuards';
import { AuthLayout } from './layouts/AuthLayout';
import { RootLayout } from './layouts/RootLayout';
import { DashboardPage } from './pages/DashboardPage';
import { FoundationPage } from './pages/FoundationPage';
import { LoginPage } from './pages/LoginPage';
import { NotFoundPage } from './pages/NotFoundPage';
import { RecordsPage } from './pages/RecordsPage';
import { RegisterPage } from './pages/RegisterPage';
import { UsersPage } from './pages/UsersPage';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <HomeRedirect />,
  },
  {
    element: <PublicOnlyRoute />,
    children: [
      {
        element: <AuthLayout />,
        children: [
          { path: '/login', element: <LoginPage /> },
          { path: '/register', element: <RegisterPage /> },
        ],
      },
    ],
  },
  {
    element: <ProtectedRoute />,
    children: [
      {
        element: <RootLayout />,
        children: [
          { path: '/app', element: <DashboardPage /> },
          { path: '/records', element: <RecordsPage /> },
          {
            path: '/users',
            element: (
              <RoleRoute allowedRoles={['admin']}>
                <UsersPage />
              </RoleRoute>
            ),
          },
          { path: '/foundation', element: <FoundationPage /> },
        ],
      },
    ],
  },
  {
    element: <AuthLayout />,
    children: [{ path: '*', element: <NotFoundPage /> }],
  },
]);
