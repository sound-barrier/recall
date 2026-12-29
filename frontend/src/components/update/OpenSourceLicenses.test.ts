import { describe, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'

import OpenSourceLicenses from '@/components/update/OpenSourceLicenses.vue'
import { setApiBacking, type ThirdPartyNotices } from '@/api-client'

const notices: ThirdPartyNotices = {
  included: true,
  components: [
    {
      name: 'modernc.org/sqlite', version: 'v1.64.0', ecosystem: 'go', license: 'BSD-3-Clause',
      texts: [{ file: 'LICENSE', body: 'Redistribution and use in source and binary forms' }],
    },
    {
      name: 'echarts', version: '6.1.0', ecosystem: 'npm', license: 'Apache-2.0',
      texts: [
        { file: 'LICENSE', body: 'Apache License Version 2.0' },
        { file: 'NOTICE', body: 'Apache ECharts Copyright The Apache Software Foundation' },
      ],
    },
  ],
}

const JBIG_SOURCE = 'https://repo.msys2.org/mingw/sources/mingw-w64-jbigkit-2.2-1.src.tar.zst'

const withSource: ThirdPartyNotices = {
  included: true,
  source_offer: 'Components with a Source link are licensed under the GNU GPL.',
  components: [{
    name: 'jbigkit', version: '2.2-1', ecosystem: 'bundled', license: 'GPL-2.0-or-later',
    texts: [{ file: 'COPYING', body: 'GNU GENERAL PUBLIC LICENSE' }], source: JBIG_SOURCE,
  }],
}

function mockNotices(result: () => Promise<ThirdPartyNotices>) {
  const fetch = vi.fn(result)
  const openURL = vi.fn()
  setApiBacking({ GetThirdPartyNotices: fetch, OpenURL: openURL })
  return Object.assign(fetch, { openURL })
}

async function openList() {
  render(OpenSourceLicenses)
  await userEvent.setup().click(screen.getByRole('button', { name: 'Open-source licenses' }))
}

describe('OpenSourceLicenses', () => {
  it('fetches nothing until the list is opened', () => {
    const fetch = mockNotices(() => Promise.resolve(notices))
    render(OpenSourceLicenses)
    expect(screen.getByRole('button', { name: 'Open-source licenses' })).toHaveAttribute('aria-expanded', 'false')
    expect(fetch).not.toHaveBeenCalled()
  })

  it('lists each component with its version and license', async () => {
    mockNotices(() => Promise.resolve(notices))
    await openList()
    const list = await screen.findByRole('list', { name: 'Open-source licenses' })
    const groups = within(list).getAllByRole('group')
    expect(groups).toHaveLength(2)
    expect(groups[0]).toHaveTextContent('modernc.org/sqlite v1.64.0 BSD-3-Clause')
    expect(screen.getByRole('button', { name: 'Open-source licenses' })).toHaveAttribute('aria-expanded', 'true')
  })

  it('shows every text of a component, NOTICE included, once it is expanded', async () => {
    mockNotices(() => Promise.resolve(notices))
    await openList()
    const list = await screen.findByRole('list', { name: 'Open-source licenses' })
    const echarts = within(list).getAllByRole('group')[1]!
    expect(echarts).not.toHaveTextContent('Apache Software Foundation')

    await userEvent.setup().click(within(echarts).getByText('echarts'))
    expect(echarts).toHaveTextContent('Apache License Version 2.0')
    expect(echarts).toHaveTextContent('Apache ECharts Copyright The Apache Software Foundation')
  })

  it('says so when this build carries no list', async () => {
    mockNotices(() => Promise.resolve({ included: false, components: [] }))
    await openList()
    expect(await screen.findByText(/This development build carries no license list/)).toBeInTheDocument()
    expect(screen.queryByRole('list', { name: 'Open-source licenses' })).not.toBeInTheDocument()
  })

  it('says so when the list cannot be read', async () => {
    mockNotices(() => Promise.reject(new Error('boom')))
    await openList()
    expect(await screen.findByRole('alert')).toHaveTextContent(/couldn't load the license list/i)
  })

  it('carries the written source offer and opens a component\'s exact source', async () => {
    const { openURL } = mockNotices(() => Promise.resolve(withSource))
    await openList()
    expect(await screen.findByText('Components with a Source link are licensed under the GNU GPL.')).toBeInTheDocument()

    const jbig = within(screen.getByRole('list', { name: 'Open-source licenses' })).getByRole('group')
    await userEvent.setup().click(within(jbig).getByText('jbigkit'))
    await userEvent.setup().click(within(jbig).getByRole('button', { name: 'Source ↗' }))
    expect(openURL).toHaveBeenCalledWith(JBIG_SOURCE)
  })

  it('offers no source link for a component whose license asks for none', async () => {
    mockNotices(() => Promise.resolve(notices))
    await openList()
    const sqlite = within(await screen.findByRole('list', { name: 'Open-source licenses' })).getAllByRole('group')[0]!
    await userEvent.setup().click(within(sqlite).getByText('modernc.org/sqlite'))
    expect(within(sqlite).queryByRole('button', { name: 'Source ↗' })).not.toBeInTheDocument()
    expect(screen.queryByText(/GNU GPL/)).not.toBeInTheDocument()
  })
})
