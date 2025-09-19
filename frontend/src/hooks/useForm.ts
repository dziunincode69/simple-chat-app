import { useCallback } from 'react';

export function useForm<T extends (...args: any[]) => any>(onSubmit: T) {
  const handleSubmit = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      e.stopPropagation();
      
      // Prevent any default browser behavior
      e.nativeEvent.preventDefault?.();
      e.nativeEvent.stopPropagation?.();
      
      try {
        await onSubmit(e);
      } catch (error) {
        console.error('Form submission error:', error);
      }
    },
    [onSubmit]
  );

  return handleSubmit;
}
