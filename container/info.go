package container

import (
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
)

// GetInstanceInfo returns instance information
func (c *DIContainer) GetInstanceInfo(serviceType interface{}) (InstanceInfo, error) {
	c.mutex.RLock()
	serviceTypeReflect := c.getServiceType(serviceType)
	descriptors, exists := c.services[serviceTypeReflect]
	if !exists || len(descriptors) == 0 {
		c.mutex.RUnlock()
		return InstanceInfo{}, &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}
	descriptor := descriptors[0]
	c.mutex.RUnlock()

	instance, err := c.Resolve(serviceType)
	if err != nil {
		return InstanceInfo{}, err
	}

	descriptor.mutex.RLock()
	info := InstanceInfo{
		Address:     fmt.Sprintf("%p", instance),
		Type:        reflect.TypeOf(instance),
		Value:       instance,
		CreatedAt:   descriptor.CreatedAt,
		AccessCount: descriptor.AccessCount,
		Metadata:    descriptor.Metadata,
	}
	descriptor.mutex.RUnlock()

	return info, nil
}

// PrettyPrint prints container information
func (c *DIContainer) PrettyPrint() {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(TableHeaderContainer)
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			var instanceInfo, addressInfo, valueInfo, dependenciesInfo string

			if descriptor.Instance != nil {
				instanceInfo = fmt.Sprintf("%T", descriptor.Instance)
				addressInfo = fmt.Sprintf("%p", descriptor.Instance)
				valueInfo = fmt.Sprintf("%T", descriptor.Instance)
				dependenciesInfo = DisplayNone
			} else {
				instanceInfo = DisplayNotInstantiated
				addressInfo = DisplayNotInstantiated
				valueInfo = DisplayNotInstantiated
				dependenciesInfo = DisplayUnknown
			}

			lifecycle := readableLifeCycles[descriptor.Lifecycle]
			name := descriptor.ServiceName
			if name == "" {
				name = DisplayUnnamed
			}

			tags := strings.Join(descriptor.Tags, ", ")
			if tags == "" {
				tags = DisplayNone
			}

			table.Append([]string{
				descriptor.ServiceType.String(),
				name,
				instanceInfo,
				lifecycle,
				addressInfo,
				valueInfo,
				dependenciesInfo,
				tags,
				fmt.Sprintf("%d", descriptor.AccessCount),
			})
		}
	}

	fmt.Println(color.New(color.Bold).Sprint("📦 Dependency Injection Container"))
	table.Render()

	if len(c.scopes) > 0 {
		fmt.Println(color.New(color.Bold).Sprint("\n🔍 Scopes"))
		for id := range c.scopes {
			fmt.Printf("- %s\n", id)
		}
	}
}

// PrettyPrint prints scope information
func (s *ScopeImpl) PrettyPrint() {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(TableHeaderScope)
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	for key, instance := range s.instances {
		info := s.parent.getInstanceInfo(instance)

		var name string
		var lifecycle string

		if strings.HasPrefix(key, KeyPrefixName) {
			name = strings.TrimPrefix(key, KeyPrefixName)

			s.parent.mutex.RLock()
			descriptor, exists := s.parent.servicesByName[name]
			s.parent.mutex.RUnlock()

			if exists {
				if lc, ok := readableLifeCycles[descriptor.Lifecycle]; ok {
					lifecycle = lc
				} else {
					lifecycle = DisplayUnknown
				}
			} else {
				lifecycle = DisplayUnknown
			}
		} else {
			name = DisplayUnnamed

			s.parent.mutex.RLock()
			descriptors, exists := s.parent.services[info.Type]
			s.parent.mutex.RUnlock()

			if exists && len(descriptors) > 0 {
				if lc, ok := readableLifeCycles[descriptors[0].Lifecycle]; ok {
					lifecycle = lc
				} else {
					lifecycle = DisplayUnknown
				}
			} else {
				lifecycle = DisplayUnknown
			}
		}

		dependencies := make([]string, 0)
		for _, dependency := range info.Dependencies {
			dependencies = append(dependencies, dependency.Address)
		}

		dependenciesInfo := DisplayNone
		if len(dependencies) > 0 {
			dependenciesInfo = strings.Join(dependencies, ", ")
		}

		table.Append([]string{
			info.Type.String(),
			name,
			fmt.Sprintf("%T", info.Value),
			lifecycle,
			info.Address,
			fmt.Sprintf("%v", info.Value),
			dependenciesInfo,
		})
	}

	fmt.Println(color.New(color.Bold).Sprintf("🔍 Scope %s", s.id))
	table.Render()
}
