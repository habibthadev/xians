import { env } from '$env/dynamic/private';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, fetch, setHeaders }) => {
  const apiUrl = (env.API_URL || 'http://localhost:8082').replace(/\/+$/, '');
  const slug = params.slug;

  try {
    const res = await fetch(`${apiUrl}/api/g/${slug}`, {
      headers: { Accept: 'application/json' },
    });

    if (!res.ok) {
      if (res.status === 401) {
        return {
          slug,
          requiresPassword: true,
          status: res.status,
          title: 'Password-Protected Gallery - xians',
          description: 'This gallery requires a password to view.',
        };
      }
      if (res.status === 410) {
        return {
          slug,
          requiresPassword: false,
          status: res.status,
          title: 'Gallery Expired - xians',
          description: 'This gallery has expired.',
        };
      }
      return {
        slug,
        requiresPassword: false,
        status: res.status,
        title: 'Gallery Not Found - xians',
        description: 'This gallery does not exist or has expired.',
      };
    }

    const data = await res.json();

    const fileCount = data.files?.length || 0;
    const title = `Gallery - xians`;
    const description = `${fileCount} file${fileCount !== 1 ? 's' : ''} shared via xians`;

    setHeaders({
      'Cache-Control': 'public, max-age=60, s-maxage=60',
    });

    return {
      slug,
      requiresPassword: false,
      status: 200,
      title,
      description,
      files: data.files || [],
      createdAt: data.createdAt,
      expiresAt: data.expiresAt,
      downloadCount: data.downloadCount,
      maxDownloads: data.maxDownloads,
      downloadLimitReached: data.downloadLimitReached ?? false,
    };
  } catch {
    // SSR couldn't reach the API — status 0 tells the client to retry.
    return {
      slug,
      requiresPassword: false,
      status: 0,
      title: 'Gallery - xians',
      description: 'Shared media gallery',
    };
  }
};
