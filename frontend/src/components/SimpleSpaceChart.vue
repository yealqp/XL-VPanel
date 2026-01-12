<template>
  <div class="space-chart">
    <div class="chart-container">
      <v-chart 
        class="chart" 
        :option="chartOption" 
        :style="{ height: '200px', width: '200px' }"
      />
    </div>
    <div class="legend">
      <div class="legend-item">
        <div class="legend-color" :style="{ backgroundColor: usedColor }"></div>
        <span>已使用: {{ formattedUsed }}{{ unit }}</span>
      </div>
      <div class="legend-item">
        <div class="legend-color" :style="{ backgroundColor: remainingColor }"></div>
        <span>剩余: {{ formattedRemaining }}{{ unit }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { PieChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent
} from 'echarts/components'
import VChart from 'vue-echarts'

// 注册必要的组件
use([
  CanvasRenderer,
  PieChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent
])

interface Props {
  used: number
  total: number
  title: string
  unit?: string
}

const props = withDefaults(defineProps<Props>(), {
  unit: 'MB'
})

const percentage = computed(() => {
  if (props.total === 0) return 0
  return Math.round((props.used / props.total) * 100)
})

const remaining = computed(() => {
  const remainingValue = Math.max(0, props.total - props.used)
  return Number(remainingValue.toFixed(4))
})

// 格式化显示用量，保留4位小数
const formattedUsed = computed(() => {
  return Number(props.used.toFixed(4))
})

const formattedRemaining = computed(() => {
  return Number(remaining.value.toFixed(4))
})

const usedColor = computed(() => {
  const percent = percentage.value
  if (percent >= 90) return '#ef4444'
  if (percent >= 70) return '#f59e0b'
  return '#10b981'
})

const remainingColor = '#e5e7eb'

const chartOption = computed(() => {
  return {
    title: {
      text: `${percentage.value}%`,
      subtext: props.title,
      left: 'center',
      top: 'center',
      textStyle: {
        fontSize: 24,
        fontWeight: 'bold',
        color: '#333'
      },
      subtextStyle: {
        fontSize: 14,
        color: '#666',
        lineHeight: 20
      }
    },
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        return `${params.name}: ${params.value}${props.unit} (${params.percent}%)`
      },
      backgroundColor: 'rgba(0, 0, 0, 0.8)',
      borderColor: 'transparent',
      textStyle: {
        color: '#fff'
      }
    },
    series: [
      {
        type: 'pie',
        radius: ['60%', '80%'],
        center: ['50%', '50%'],
        startAngle: 90,
        data: [
          {
            value: formattedUsed.value,
            name: '已使用',
            itemStyle: {
              color: usedColor.value,
              borderRadius: 8,
              borderColor: '#fff',
              borderWidth: 2
            }
          },
          {
            value: formattedRemaining.value,
            name: '剩余',
            itemStyle: {
              color: remainingColor,
              borderRadius: 8,
              borderColor: '#fff',
              borderWidth: 2
            }
          }
        ],
        label: {
          show: false
        },
        labelLine: {
          show: false
        },
        emphasis: {
          scale: true,
          scaleSize: 5,
          itemStyle: {
            shadowBlur: 10,
            shadowOffsetX: 0,
            shadowColor: 'rgba(0, 0, 0, 0.3)'
          }
        },
        animationType: 'scale',
        animationEasing: 'elasticOut',
        animationDelay: () => Math.random() * 200
      }
    ]
  }
})
</script>

<style scoped>
.space-chart {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  border-radius: 12px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.chart-container {
  position: relative;
  margin-bottom: 20px;
  background: white;
  border-radius: 50%;
  padding: 10px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.chart {
  margin: 0 auto;
  transition: transform 0.3s ease;
}

.chart:hover {
  transform: scale(1.02);
}

.legend {
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: white;
  padding: 16px;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  min-width: 200px;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 14px;
  font-weight: 500;
  color: #374151;
  transition: transform 0.2s ease;
}

.legend-item:hover {
  transform: translateX(4px);
}

.legend-color {
  width: 16px;
  height: 16px;
  border-radius: 4px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
  flex-shrink: 0;
}
</style>