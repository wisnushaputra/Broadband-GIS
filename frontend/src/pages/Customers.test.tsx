import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import CustomersPage from './Customers';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

// Mock the WebSocket hook
vi.mock('@/hooks/useWebSocket', () => ({
  useWebSocketEvent: vi.fn(),
}));

// Mock react-router components if used (though not used directly in CustomersPage it might be in children)
vi.mock('react-router-dom', () => ({
  Link: ({ children }: { children: React.ReactNode }) => <a>{children}</a>,
}));

// Mock the fetch function implicitly by mocking useQuery
vi.mock('@tanstack/react-query', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-query')>();
  return {
    ...actual,
    useQuery: vi.fn(),
  };
});

import { useQuery } from '@tanstack/react-query';

describe('CustomersPage', () => {
  it('renders loading state initially', () => {
    (useQuery as any).mockReturnValue({
      isLoading: true,
      data: null,
      error: null,
    });

    const queryClient = new QueryClient();

    render(
      <QueryClientProvider client={queryClient}>
        <CustomersPage />
      </QueryClientProvider>
    );

    expect(screen.getByText(/Loading customers.../i)).toBeInTheDocument();
  });

  it('renders customer data when loaded', () => {
    (useQuery as any).mockImplementation(({ queryKey }: any) => {
      if (queryKey[0] === 'customers') {
        return {
          isLoading: false,
          data: {
            data: [
              {
                id: 1,
                customer_id: 'CUST-001',
                name: 'John Doe',
                address: '123 Main St',
                onu_serial_number: 'ZTEG12345678',
              },
            ],
            total: 1,
          },
          error: null,
        };
      }
      return { isLoading: false, data: null, error: null };
    });

    const queryClient = new QueryClient();

    render(
      <QueryClientProvider client={queryClient}>
        <CustomersPage />
      </QueryClientProvider>
    );

    expect(screen.getByText('John Doe')).toBeInTheDocument();
    expect(screen.getByText('CUST-001')).toBeInTheDocument();
    expect(screen.getByText('ZTEG12345678')).toBeInTheDocument();
  });
});
